package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEarlyQuestionFinishWhenAllPlayersAnswer(t *testing.T) {
	r := NewRoom("test")

	p1 := &Player{ID: "p1", Nickname: "Ali", Online: true}
	p2 := &Player{ID: "p2", Nickname: "Ayse", Online: true}

	if err := r.Join(p1); err != nil {
		t.Fatalf("join p1 failed: %v", err)
	}
	if err := r.Join(p2); err != nil {
		t.Fatalf("join p2 failed: %v", err)
	}

	quiz := &Quiz{
		ID:    1,
		Title: "Test Quiz",
		Questions: []Question{
			{
				ID:            101,
				Text:          "2 + 2?",
				Options:       []string{"3", "4", "5"},
				CorrectOption: 1,
				Duration:      5 * time.Second,
			},
		},
	}

	r.mu.Lock()
	r.game.quiz = quiz
	r.startQuestionLocked()
	originalDeadline := r.game.questionDeadline
	r.mu.Unlock()

	optCorrect := 1
	optWrong := 0

	// First player answers: question should stay open.
	if !r.SubmitAnswer("p1", 101, &optCorrect) {
		t.Fatal("expected p1 answer to be accepted")
	}

	r.mu.Lock()
	if r.game.phase != PhaseQuestion {
		t.Fatalf("expected PhaseQuestion after 1/2 answers, got %v", r.game.phase)
	}
	r.mu.Unlock()

	// Second (last) player answers: question should finish immediately.
	if !r.SubmitAnswer("p2", 101, &optWrong) {
		t.Fatal("expected p2 answer to be accepted")
	}

	r.mu.Lock()
	if r.game.phase != PhaseResults {
		t.Fatalf("expected PhaseResults immediately after all players answered, got %v", r.game.phase)
	}
	if !r.game.questionDeadline.Equal(originalDeadline) {
		t.Error("expected original questionDeadline to remain unchanged for scoring")
	}
	scoreAfterEarlyFinish := p1.Score
	if scoreAfterEarlyFinish <= 10 {
		t.Errorf("expected speed bonus score > 10 for p1, got %d", scoreAfterEarlyFinish)
	}
	if p2.Score != 0 {
		t.Errorf("expected score 0 for wrong answer, got %d", p2.Score)
	}
	r.mu.Unlock()

	// Late duplicate submission after early finish must be rejected.
	if r.SubmitAnswer("p1", 101, &optCorrect) {
		t.Error("expected duplicate answer after early finish to be rejected")
	}

	// Even if an old timer callback executes after finish, scores must not double.
	r.mu.Lock()
	r.finishQuestionLocked()
	if p1.Score != scoreAfterEarlyFinish {
		t.Errorf("expected p1 score to remain %d, got %d", scoreAfterEarlyFinish, p1.Score)
	}
	r.mu.Unlock()
}

func TestOfflinePlayerIncludedInTotalCount(t *testing.T) {
	r := NewRoom("test")

	p1 := &Player{ID: "p1", Nickname: "Ali", Online: true}
	p2 := &Player{ID: "p2", Nickname: "Veli", Online: false}

	r.players[p1.ID] = p1
	r.players[p2.ID] = p2

	quiz := &Quiz{
		ID:    1,
		Title: "Test Quiz",
		Questions: []Question{
			{
				ID:            201,
				Text:          "Test?",
				Options:       []string{"A", "B"},
				CorrectOption: 0,
				Duration:      10 * time.Second,
			},
		},
	}

	r.mu.Lock()
	r.game.quiz = quiz
	r.startQuestionLocked()
	r.mu.Unlock()

	opt := 0
	if !r.SubmitAnswer("p1", 201, &opt) {
		t.Fatal("expected p1 answer to be accepted")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.game.phase != PhaseQuestion {
		t.Fatalf("expected PhaseQuestion while offline player has not answered, got %v", r.game.phase)
	}
	if r.game.questionTimer != nil {
		r.game.questionTimer.Stop()
	}
}

func TestNetworkAddressValidationAndEndpoints(t *testing.T) {
	if _, ok := parseValidLocalIPv4("127.0.0.1"); ok {
		t.Error("127.0.0.1 must not be accepted as a local LAN IP")
	}
	if _, ok := parseValidLocalIPv4("localhost"); ok {
		t.Error("localhost must not be accepted")
	}
	if _, ok := parseValidLocalIPv4("169.254.10.20"); ok {
		t.Error("link-local IP must not be accepted")
	}

	ip, ok := parseValidLocalIPv4("192.168.1.10")
	if !ok || ip.String() != "192.168.1.10" {
		t.Fatalf("expected 192.168.1.10 to be valid, got %v (ok=%v)", ip, ok)
	}

	wifiScore := scoreAddress(net.ParseIP("192.168.1.10").To4(), "Wi-Fi", false)
	linuxWifiScore := scoreAddress(net.ParseIP("192.168.1.11").To4(), "wlo1", false)
	vboxScore := scoreAddress(net.ParseIP("192.168.56.1").To4(), "VirtualBox Host-Only Network", true)
	if wifiScore <= vboxScore {
		t.Errorf("expected Wi-Fi score (%d) > VirtualBox score (%d)", wifiScore, vboxScore)
	}
	if linuxWifiScore != wifiScore {
		t.Errorf("expected Linux wlo1 score (%d) to match Wi-Fi score (%d)", linuxWifiScore, wifiScore)
	}

	app := &App{
		adminCode:    "abcd1234",
		adminSession: "admin-token",
		port:         8080,
		configuredIP: "192.168.1.10",
	}

	// Unauthorized access must fail
	unauthReq := httptest.NewRequest(http.MethodGet, "/admin/qr", nil)
	unauthRec := httptest.NewRecorder()
	app.handleAdminQR(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthorized QR request, got %d", unauthRec.Code)
	}

	// Network info endpoint
	netReq := httptest.NewRequest(http.MethodGet, "/admin/network", nil)
	netReq.AddCookie(&http.Cookie{Name: "admin_session", Value: app.adminSession})
	netRec := httptest.NewRecorder()
	app.handleAdminNetwork(netRec, netReq)
	if netRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /admin/network, got %d", netRec.Code)
	}
	var info NetworkInfoResponse
	if err := json.NewDecoder(netRec.Body).Decode(&info); err != nil {
		t.Fatalf("failed to decode network info: %v", err)
	}
	if info.Selected == nil || info.Selected.URL != "http://192.168.1.10:8080/" {
		t.Fatalf("unexpected selected URL: %+v", info.Selected)
	}

	// QR PNG endpoint
	qrReq := httptest.NewRequest(http.MethodGet, "/admin/qr?ip=192.168.1.10", nil)
	qrReq.AddCookie(&http.Cookie{Name: "admin_session", Value: app.adminSession})
	qrRec := httptest.NewRecorder()
	app.handleAdminQR(qrRec, qrReq)
	if qrRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /admin/qr, got %d", qrRec.Code)
	}
	if ct := qrRec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("expected image/png Content-Type, got %q", ct)
	}
	pngHeader := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if !bytes.HasPrefix(qrRec.Body.Bytes(), pngHeader) {
		t.Error("expected response body to be a valid PNG image")
	}

	// Loopback IP query must be rejected
	badQRReq := httptest.NewRequest(http.MethodGet, "/admin/qr?ip=127.0.0.1", nil)
	badQRReq.AddCookie(&http.Cookie{Name: "admin_session", Value: app.adminSession})
	badQRRec := httptest.NewRecorder()
	app.handleAdminQR(badQRRec, badQRReq)
	if badQRRec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for loopback IP in /admin/qr, got %d", badQRRec.Code)
	}
}
