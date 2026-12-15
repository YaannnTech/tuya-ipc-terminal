package tuya

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const (
	testSid    = "SIDSECRET1234567890abcdef"
	testEcode  = "ECODESECRET0987654321"
	testClient = "CLIENTIDSECRET12345"
	testPasswd = "hunter2-very-secret"
	testUID    = "uid-visible-123"
	testCookie = "COOKIESECRET5555"
	testToken  = "LOGINTOKENSECRET777"
)

func TestExplainMessage(t *testing.T) {
	tests := []struct {
		msg      string
		contains string
	}{
		{"账号或密码错误！", "wrong account or password"},
		{"内部错误", "internal error"},
		{"something else", ""},
	}
	for _, tt := range tests {
		got := ExplainMessage(tt.msg)
		if !strings.HasPrefix(got, tt.msg) {
			t.Errorf("ExplainMessage(%q) = %q, original text not kept", tt.msg, got)
		}
		if tt.contains == "" && got != tt.msg {
			t.Errorf("ExplainMessage(%q) = %q, want unchanged", tt.msg, got)
		}
		if !strings.Contains(got, tt.contains) {
			t.Errorf("ExplainMessage(%q) = %q, want %q in it", tt.msg, got, tt.contains)
		}
	}
}

func testLoginServer(t *testing.T, loginMsg string) *httptest.Server {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pbKey := base64.StdEncoding.EncodeToString(der)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/token":
			fmt.Fprintf(w, `{"success":true,"result":{"token":%q,"pbKey":%q}}`, testToken, pbKey)
		case "/api/private/email/login":
			fmt.Fprintf(w, `{"success":false,"errorMsg":%q}`, loginMsg)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestPasswordLoginExplainsKnownMessages(t *testing.T) {
	for _, msg := range []string{"账号或密码错误！", "内部错误"} {
		server := testLoginServer(t, msg)
		_, err := PasswordLogin(context.Background(), server.Client(), testServerHost(server), "user@example.com", testPasswd, "49")
		if err == nil {
			t.Fatalf("%q: PasswordLogin succeeded, want error", msg)
		}
		if !strings.Contains(err.Error(), msg) {
			t.Errorf("error %q lost the original message %q", err, msg)
		}
		if !strings.Contains(err.Error(), " (") {
			t.Errorf("error %q has no English explanation", err)
		}
		if strings.Contains(err.Error(), testPasswd) {
			t.Errorf("error %q leaks the password", err)
		}
	}
}

func TestPasswordLoginErrorTypes(t *testing.T) {
	server := testLoginServer(t, "内部错误")
	_, err := PasswordLogin(context.Background(), server.Client(), testServerHost(server), "user@example.com", testPasswd, "49")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "内部错误" || apiErr.Error() == apiErr.Message {
		t.Errorf("API failure err = %#v, want *APIError with original and explained message", err)
	}

	closed := testLoginServer(t, "内部错误")
	client, host := closed.Client(), testServerHost(closed)
	closed.Close()
	_, err = PasswordLogin(context.Background(), client, host, "user@example.com", testPasswd, "49")
	if err == nil || errors.As(err, &apiErr) {
		t.Errorf("transport failure err = %#v, want non-API error", err)
	}
}

func TestGetLoginTokenFailureIsAnError(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":false,"errorMsg":"内部错误"}`)
	}))
	defer server.Close()

	resp, err := GetLoginToken(context.Background(), server.Client(), testServerHost(server), "user@example.com", "49")
	if err == nil || resp != nil {
		t.Fatalf("GetLoginToken = %v, %v, want error", resp, err)
	}
	if !strings.Contains(err.Error(), "内部错误") {
		t.Errorf("err = %q, want original message", err)
	}
}

func TestRedactSecret(t *testing.T) {
	if got := RedactSecret(""); got != "(empty)" {
		t.Errorf("empty = %q", got)
	}
	if got := RedactSecret("abcd"); strings.Contains(got, "abcd") {
		t.Errorf("short secret leaked: %q", got)
	}
	got := RedactSecret(testSid)
	if !strings.HasPrefix(got, testSid[:4]) || strings.Contains(got, testSid[:5]) {
		t.Errorf("RedactSecret = %q, want only the first 4 characters", got)
	}
}

func TestCheckLoginSessionDebugOutputHasNoSecrets(t *testing.T) {
	t.Setenv("TUYA_DEBUG", "1")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session", Value: testCookie})
		switch r.URL.Path {
		case "/api/new/common/homeList":
			fmt.Fprint(w, `{"success":true,"result":[{"gid":7}]}`)
		case "/api/new/common/roomList":
			fmt.Fprint(w, `{"success":true,"result":[{"deviceList":[
				{"deviceId":"CAMERASECRET12345","deviceName":"Camera","productId":"camera-product","category":"sp"},
				{"deviceId":"NONCAMERASECRET67890","deviceName":"Other","productId":"other-product","category":"kg"}
			]}]}`)
		case "/api/new/playback/shareList":
			fmt.Fprint(w, `{"success":true,"result":{"securityWebCShareInfoList":[
				{"deviceInfoList":[{"deviceId":"CAMERASECRET12345","deviceName":"Camera","productId":"camera-product","category":"sp"}]}
			]}}`)
		}
	}))
	defer server.Close()

	result := &LoginResult{
		Uid:      testUID,
		Sid:      testSid,
		Ecode:    testEcode,
		ClientId: testClient,
		Domain:   Domain{RegionCode: "EU", MobileApiUrl: "https://a1.tuyaeu.com"},
	}
	var out bytes.Buffer
	CheckLoginSession(context.Background(), &out, server.Client(), testServerHost(server), result, true)

	text := out.String()
	for _, secret := range []string{
		testSid, testEcode, testClient, testPasswd, testCookie, testToken, testUID,
		"CAMERASECRET12345", "NONCAMERASECRET67890",
	} {
		if strings.Contains(text, secret) {
			t.Errorf("debug output contains secret %q:\n%s", secret, text)
		}
	}
	for _, want := range []string{
		"uid fingerprint: " + uidFingerprint(testUID),
		"region code: EU",
		"sid present: true",
		"home count: 1",
		"device count: 2 (cameras: 1)",
		"device: \"Camera\", category: sp, product id: camera-product",
		"device: \"Other\", category: kg, product id: other-product",
		"camera: yes",
		"camera: no",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("debug output lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Warning") {
		t.Errorf("unexpected warning with one camera:\n%s", text)
	}
}

func TestPrintDeviceDebug(t *testing.T) {
	devices := []Device{
		{DeviceName: "Camera", Category: "sp", ProductId: "camera-product", DeviceId: "CAMERASECRET12345"},
		{DeviceName: "Other", Category: "kg", ProductId: "other-product", DeviceId: "NONCAMERASECRET67890"},
		{DeviceName: "Uncategorized", DeviceId: "EMPTYCATEGORYSECRET"},
	}
	var out bytes.Buffer
	PrintDeviceDebug(&out, devices)

	text := out.String()
	for _, want := range []string{
		"device: \"Camera\", category: sp, product id: camera-product",
		"device: \"Other\", category: kg, product id: other-product",
		"device: \"Uncategorized\", category: (empty)",
		"camera: yes",
		"camera: no",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("device debug output lacks %q:\n%s", want, text)
		}
	}
	for _, secret := range []string{"CAMERASECRET12345", "NONCAMERASECRET67890", "EMPTYCATEGORYSECRET"} {
		if strings.Contains(text, secret) {
			t.Errorf("device debug output contains full device ID %q:\n%s", secret, text)
		}
	}
	if !strings.Contains(text, RedactSecret(devices[0].DeviceId)) {
		t.Errorf("device debug output lacks redacted ID:\n%s", text)
	}
}

func TestCheckLoginSessionWarnsWithoutCameras(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{"success":true,"result":[]}`)
	}))
	defer server.Close()

	var out bytes.Buffer
	CheckLoginSession(context.Background(), &out, server.Client(), testServerHost(server), &LoginResult{}, true)
	if !strings.Contains(out.String(), "no cameras") || !strings.Contains(out.String(), OEMLoginHint) {
		t.Errorf("want warning with OEM hint, got:\n%s", out.String())
	}
	if strings.Contains(out.String(), "TUYA_DEBUG login result") {
		t.Errorf("debug output without TUYA_DEBUG:\n%s", out.String())
	}

	requests.Store(0)
	out.Reset()
	CheckLoginSession(context.Background(), &out, server.Client(), testServerHost(server), &LoginResult{}, false)
	if out.Len() != 0 || requests.Load() != 0 {
		t.Errorf("QR login without debug must be silent and make no requests, got %q, %d requests", out.String(), requests.Load())
	}
}

func TestIsCameraCategory(t *testing.T) {
	tests := []struct {
		category string
		want     bool
	}{
		{category: "sp", want: true},
		{category: "dghsxj", want: true},
		{category: "cdsxj", want: true},
		{category: "sp_wnq", want: true},
		{category: "ksdjml", want: true},
		{category: "kscwwsq", want: true},
		{category: "cwwsq", want: false},
		{category: "unknown", want: false},
		{category: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.category, func(t *testing.T) {
			if got := IsCameraCategory(tt.category); got != tt.want {
				t.Errorf("IsCameraCategory(%q) = %t, want %t", tt.category, got, tt.want)
			}
		})
	}
}

func TestIsWrongCredentials(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{apiError("账号或密码错误！"), true},
		{fmt.Errorf("wrapped: %w", apiError("账号或密码错误！")), true},
		{apiError("内部错误"), false},
		{errors.New("账号或密码错误！"), false},
		{nil, false},
	} {
		if got := IsWrongCredentials(tc.err); got != tc.want {
			t.Errorf("IsWrongCredentials(%v) = %t, want %t", tc.err, got, tc.want)
		}
	}
}

func TestPrintDeviceDebugQuotesNames(t *testing.T) {
	var out bytes.Buffer
	PrintDeviceDebug(&out, []Device{{DeviceName: "Cat\nfeeder", Category: "cwwsq", DeviceId: "FEEDERSECRET123"}})

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("want a header and one device line, got %d lines:\n%s", len(lines), out.String())
	}
	if !strings.Contains(lines[1], `device: "Cat\nfeeder"`) {
		t.Errorf("device name not quoted: %s", lines[1])
	}
}

func TestDebugErrorHidesHTTPBody(t *testing.T) {
	err := fmt.Errorf("get config: %w", &HTTPError{StatusCode: 403, Body: `{"devId":"FULLDEVICEID123","token":"SECRETTOKEN"}`})
	if !strings.Contains(err.Error(), "FULLDEVICEID123") {
		t.Fatalf("HTTPError.Error changed: %s", err)
	}
	got := DebugError(err)
	if got != "HTTP error: 403 (response body not shown)" {
		t.Errorf("DebugError = %q", got)
	}
	if got := DebugError(apiError("内部错误")); !strings.Contains(got, "internal error") {
		t.Errorf("DebugError(APIError) = %q, want the English explanation", got)
	}
	if got := DebugError(errors.New("timeout")); got != "timeout" {
		t.Errorf("DebugError(other) = %q", got)
	}
}
