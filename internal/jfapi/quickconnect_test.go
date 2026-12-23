package jfapi

import (
	"net/http"
	"testing"
	"time"
)

const tvHeader = `MediaBrowser Client="Android TV", Device="Living Room", DeviceId="tv-1", Version="0.18"`

func (r *rig) startCode() quickConnectDTO {
	r.Helper()
	var started quickConnectDTO
	decode(r.T, r.send(http.MethodPost, "/QuickConnect/Initiate", "", map[string]string{"Authorization": tvHeader}).body, &started)
	if len(started.Code) != codeDigits || len(started.Secret) != 64 || started.Authenticated || started.DeviceName != "Living Room" {
		r.Fatalf("the code = %+v", started)
	}
	return started
}

func (r *rig) redeem(secret string) reply {
	r.Helper()
	return r.send(http.MethodPost, "/Users/AuthenticateWithQuickConnect", `{"Secret":"`+secret+`"}`, nil)
}

func TestQuickConnectSignsADeviceIn(t *testing.T) {
	r := newRig(t)
	if body := string(r.send(http.MethodGet, "/QuickConnect/Enabled", "", nil).body); body != "true" {
		t.Errorf("enabled = %s", body)
	}
	started := r.startCode()
	if res := r.redeem(started.Secret); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a code nobody approved answered %d", res.StatusCode)
	}
	if res := r.send(http.MethodPost, "/QuickConnect/Authorize?code="+started.Code, "", nil); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a stranger approved a code: %d", res.StatusCode)
	}
	if body := string(r.do(http.StatusOK, http.MethodPost, "/QuickConnect/Authorize?code="+started.Code, "").body); body != "true" {
		t.Errorf("authorize = %s", body)
	}
	var state quickConnectDTO
	decode(t, r.send(http.MethodGet, "/QuickConnect/Connect?secret="+started.Secret, "", nil).body, &state)
	if !state.Authenticated {
		t.Error("the device does not learn that it was approved")
	}
	var login struct {
		AccessToken string
		User        struct{ ID string }
	}
	decode(t, r.redeem(started.Secret).body, &login)
	user, device, err := r.store.UserByToken(t.Context(), login.AccessToken)
	if err != nil || user.ID != r.user.ID || login.User.ID != r.user.ID || device.Name != "Living Room" {
		t.Errorf("signed in as %+v on %+v, %v", user, device, err)
	}
	if res := r.redeem(started.Secret); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("a used secret answered %d", res.StatusCode)
	}
	r.do(http.StatusNotFound, http.MethodPost, "/QuickConnect/Authorize?code="+started.Code, "")
}

func TestQuickConnectCodesExpire(t *testing.T) {
	r := newRig(t)
	started := r.startCode()
	r.server.quick.now = func() time.Time { return time.Now().Add(quickConnectTTL + time.Second) }
	if res := r.send(http.MethodGet, "/QuickConnect/Connect?secret="+started.Secret, "", nil); res.StatusCode != http.StatusNotFound {
		t.Errorf("an old code answered %d", res.StatusCode)
	}
	r.do(http.StatusNotFound, http.MethodPost, "/QuickConnect/Authorize?code="+started.Code, "")
}

func TestQuickConnectNeedsADeviceAndIsBounded(t *testing.T) {
	r := newRig(t)
	if res := r.send(http.MethodPost, "/QuickConnect/Initiate", "", nil); res.StatusCode != http.StatusBadRequest {
		t.Errorf("a request without a device answered %d", res.StatusCode)
	}
	for i := range maxQuickConnects {
		if _, err := r.server.quick.start(Device{ID: itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.server.quick.start(Device{ID: "0"}); err != nil {
		t.Errorf("a device that asks again was refused: %v", err)
	}
	if res := r.send(http.MethodPost, "/QuickConnect/Initiate", "", map[string]string{"Authorization": tvHeader}); res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("a flood of codes answered %d", res.StatusCode)
	}
}

func TestAMemberCannotApproveForSomebodyElse(t *testing.T) {
	r := newRig(t)
	member, err := r.store.CreateUser(t.Context(), "guest", testPassword, false)
	if err != nil {
		t.Fatal(err)
	}
	token, err := r.store.IssueToken(t.Context(), member.ID, Device{ID: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	started := r.startCode()
	path := "/QuickConnect/Authorize?code=" + started.Code + "&userId=" + r.user.ID
	if res := r.send(http.MethodPost, path, "", map[string]string{"X-Emby-Token": token}); res.StatusCode != http.StatusForbidden {
		t.Errorf("approving for an administrator answered %d", res.StatusCode)
	}
}

func TestADeletedUserIsNotSignedIn(t *testing.T) {
	r := newRig(t)
	member, err := r.store.CreateUser(t.Context(), "guest", testPassword, false)
	if err != nil {
		t.Fatal(err)
	}
	started := r.startCode()
	if _, err := r.server.ApproveCode(t.Context(), started.Code, member.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.store.DeleteUser(t.Context(), member.ID); err != nil {
		t.Fatal(err)
	}
	if res := r.redeem(started.Secret); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("a deleted user answered %d", res.StatusCode)
	}
}
