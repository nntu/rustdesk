package service

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"rustdesk-api/model"
)

func TestEnrichAuditConns(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Peer{}, &model.AuditConn{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	DB = db

	alice := &model.User{Username: "alice"}
	bob := &model.User{Username: "bob"}
	db.Create(alice)
	db.Create(bob)

	db.Create(&model.Peer{Id: "111111111", Hostname: "laptop-alice", UserId: alice.Id, LastOnlineIp: "192.168.1.190", LastOnlineTime: 1000})
	db.Create(&model.Peer{Id: "222222222", Hostname: "pc-bob", Alias: "Bob-Workstation", UserId: bob.Id, LastOnlineIp: "10.0.0.5", LastOnlineTime: 1000})

	conns := []*model.AuditConn{
		// Case 1: Explicit FromPeer
		{PeerId: "222222222", FromPeer: "111111111", Ip: "192.168.1.190"},
		// Case 2: Empty FromPeer, inferred from IP
		{PeerId: "222222222", FromPeer: "", Ip: "192.168.1.190"},
	}

	(&AuditService{}).EnrichAuditConns(conns)

	if conns[0].PeerHostname != "Bob-Workstation" || conns[0].PeerUsername != "bob" {
		t.Fatalf("unexpected target enrichment: %+v", conns[0])
	}
	if conns[0].FromHostname != "laptop-alice" || conns[0].FromUsername != "alice" || conns[0].FromInferred {
		t.Fatalf("unexpected explicit source enrichment: %+v", conns[0])
	}

	if !conns[1].FromInferred || conns[1].FromInferredPeerId != "111111111" || conns[1].FromHostname != "laptop-alice" || conns[1].FromUsername != "alice" {
		t.Fatalf("unexpected inferred source enrichment: %+v", conns[1])
	}
}
