package screenstream

import (
	"testing"
	"time"
)

func TestSessionTicketsAreRoleBoundAndSingleUse(t *testing.T) {
	registry := NewRegistry()
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	session, err := registry.Create("owner-1", now)
	if err != nil {
		t.Fatal(err)
	}
	if session.ID == "" || session.DeviceTicket == "" || session.ViewerTicket == "" {
		t.Fatal("session and both tickets must be issued")
	}
	if session.DeviceTicket == session.ViewerTicket {
		t.Fatal("device and viewer tickets must be distinct")
	}
	if err := registry.Claim(session.ID, RoleViewer, session.DeviceTicket, now.Add(time.Second)); err == nil {
		t.Fatal("device ticket must not authorize viewer")
	}
	if err := registry.Claim(session.ID, RoleDevice, session.DeviceTicket, now.Add(time.Second)); err != nil {
		t.Fatalf("device claim failed: %v", err)
	}
	if err := registry.Claim(session.ID, RoleDevice, session.DeviceTicket, now.Add(2*time.Second)); err == nil {
		t.Fatal("device ticket must be single-use")
	}
	if err := registry.Claim(session.ID, RoleViewer, session.ViewerTicket, now.Add(2*time.Second)); err != nil {
		t.Fatalf("viewer claim failed: %v", err)
	}
}

func TestSessionTicketsExpire(t *testing.T) {
	registry := NewRegistry()
	now := time.Now().UTC()
	session, err := registry.Create("owner-1", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Claim(session.ID, RoleViewer, session.ViewerTicket, now.Add(SessionTTL+time.Second)); err == nil {
		t.Fatal("expired viewer ticket must be rejected")
	}
}

func TestUnknownSessionAndTicketAreRejected(t *testing.T) {
	registry := NewRegistry()
	now := time.Now().UTC()
	session, err := registry.Create("owner-1", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Claim("missing", RoleViewer, session.ViewerTicket, now); err == nil {
		t.Fatal("unknown session must be rejected")
	}
	if err := registry.Claim(session.ID, RoleViewer, "invalid-ticket", now); err == nil {
		t.Fatal("unknown ticket must be rejected")
	}
}

func TestSessionCanOnlyBeRevokedByItsOwner(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if registry.Revoke(session.ID, "owner-2") {
		t.Fatal("another owner must not revoke the session")
	}
	if !registry.Revoke(session.ID, "owner-1") {
		t.Fatal("owner should be able to revoke the session")
	}
	if err := registry.Claim(session.ID, RoleViewer, session.ViewerTicket, time.Now().UTC()); err == nil {
		t.Fatal("revoked session ticket must be rejected")
	}
}
