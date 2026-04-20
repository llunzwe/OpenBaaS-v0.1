package domain

import "testing"

func TestNewChannel(t *testing.T) {
	c, err := NewChannel("mychannel", "myconsortium", "AND('Org1MSP.peer')", []string{"Org1MSP"}, 2, nil, nil, "spiffe://test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.ChannelID() != "mychannel" {
		t.Errorf("expected channel_id mychannel, got %s", c.ChannelID())
	}
	if c.Status() != ChannelStatusPendingGenesis {
		t.Errorf("expected status PENDING_GENESIS, got %s", c.Status())
	}
}

func TestNewChannel_Validation(t *testing.T) {
	_, err := NewChannel("", "consortium", "policy", []string{"Org1"}, 1, nil, nil, "actor")
	if err == nil {
		t.Fatal("expected error for empty channel_id")
	}
	_, err = NewChannel("ch", "", "policy", []string{"Org1"}, 1, nil, nil, "actor")
	if err == nil {
		t.Fatal("expected error for empty consortium_name")
	}
	_, err = NewChannel("ch", "consortium", "policy", []string{}, 1, nil, nil, "actor")
	if err == nil {
		t.Fatal("expected error for empty member_msp_ids")
	}
}

func TestChannel_UpdateStatus(t *testing.T) {
	c, _ := NewChannel("ch", "consortium", "policy", []string{"Org1"}, 1, nil, nil, "actor")

	tests := []struct {
		from  ChannelStatus
		to    ChannelStatus
		valid bool
	}{
		{ChannelStatusPendingGenesis, ChannelStatusGenesisCreated, true},
		{ChannelStatusPendingGenesis, ChannelStatusActive, false},
		{ChannelStatusActive, ChannelStatusFrozen, true},
		{ChannelStatusFrozen, ChannelStatusActive, true},
		{ChannelStatusFrozen, ChannelStatusPendingGenesis, false},
	}

	for _, tt := range tests {
		c.status = tt.from
		err := c.UpdateStatus(tt.to, "test")
		if tt.valid && err != nil {
			t.Errorf("expected valid transition from %s to %s, got error: %v", tt.from, tt.to, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("expected invalid transition from %s to %s", tt.from, tt.to)
		}
	}
}

func TestChannel_AddPeer(t *testing.T) {
	c, _ := NewChannel("ch", "consortium", "policy", []string{"Org1"}, 1, nil, nil, "actor")
	c.SetGenesisBlockHash([]byte("hash"))
	peer, _ := NewPeer("Org1MSP", "peer1", 7051, FactorySiteLocationRackzar, PeerRoleAnchor, true, nil)
	if err := c.AddPeer(*peer); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.Peers()) != 1 {
		t.Fatalf("expected 1 peer, got %d", len(c.Peers()))
	}
}

func TestChannel_RemovePeer(t *testing.T) {
	c, _ := NewChannel("ch", "consortium", "policy", []string{"Org1"}, 1, nil, nil, "actor")
	c.SetGenesisBlockHash([]byte("hash"))
	peer, _ := NewPeer("Org1MSP", "peer1", 7051, FactorySiteLocationRackzar, PeerRoleAnchor, true, nil)
	c.AddPeer(*peer)
	if err := c.RemovePeer("Org1MSP", "maintenance"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.Peers()) != 0 {
		t.Fatalf("expected 0 peers, got %d", len(c.Peers()))
	}
	if err := c.RemovePeer("Org1MSP", "maintenance"); err == nil {
		t.Fatal("expected error removing non-existent peer")
	}
}

func TestPeer_Validate(t *testing.T) {
	tests := []struct {
		name string
		peer Peer
		ok   bool
	}{
		{"valid", Peer{mspID: "Org1", host: "h", port: 7051, location: FactorySiteLocationRackzar}, true},
		{"missing msp", Peer{host: "h", port: 7051, location: FactorySiteLocationRackzar}, false},
		{"invalid port", Peer{mspID: "Org1", host: "h", port: 0, location: FactorySiteLocationRackzar}, false},
		{"invalid location", Peer{mspID: "Org1", host: "h", port: 7051, location: "invalid"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.peer.Validate()
			if tt.ok && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
			if !tt.ok && err == nil {
				t.Error("expected invalid, got nil")
			}
		})
	}
}
