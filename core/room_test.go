package core

import (
	"testing"
)

func TestRoomManagement(t *testing.T) {
	// Test NewRoom
	room := NewRoom(nil)
	if room == nil {
		t.Fatal("NewRoom returned nil")
	}
	if room.ID == "" {
		t.Error("Room ID is empty")
	}

	// Test GetRoom
	retrievedRoom := GetRoom(room.ID)
	if retrievedRoom != room {
		t.Error("GetRoom returned different room or nil")
	}

	// Test NewSession
	session := room.NewSession(nil)
	if session == nil {
		t.Fatal("NewSession returned nil")
	}
	if session.ID == "" {
		t.Error("Session ID is empty")
	}
	if session.CalleeConn != nil { // We passed nil
		t.Error("Session CalleeConn should be nil")
	}

	// Test GetSession
	retrievedSession := room.GetSession(session.ID)
	if retrievedSession != session {
		t.Error("GetSession returned different session or nil")
	}

	// Test RemoveRoom
	RemoveRoom(room.ID)
	if GetRoom(room.ID) != nil {
		t.Error("RemoveRoom failed to remove room")
	}
}
