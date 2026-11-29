package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"

	"github.com/fabiotomasoni/distributed_kv_db/internal/config"
	"github.com/fabiotomasoni/distributed_kv_db/internal/peerprotocol"
	"github.com/fabiotomasoni/distributed_kv_db/internal/storageformat"
)

// ChunkReceipt is detached from the one bounded, owner-only receive buffer.
// Accepted partial receipt is volatile and never proof of replication.
type ChunkReceipt struct {
	ID                       string
	Index, Term, Total, Next uint64
	Accepted, Ready          bool
	Image                    []byte
}
type Chunks struct {
	receipt           ChunkReceipt
	leader            string
	term, epoch, last uint64
	data              []byte
}

func (s *Chunks) Reset()     { *s = Chunks{} }
func (s *Chunks) Bytes() int { return len(s.data) }
func (s *Chunks) Fence(now, term, epoch uint64, leader string) {
	if s.receipt.ID != "" && (s.term != term || s.epoch != epoch || s.leader != leader || now-s.last >= 5000) {
		s.Reset()
	}
}

// Offer requires a schema-validated M04 request and monotonically increasing time.
// Term/leader admission and obsolete decisions belong to the real Raft owner.
func (s *Chunks) Offer(c config.Config, req peerprotocol.Message, now, epoch uint64) ChunkReceipt {
	var b struct {
		ID         string `json:"snapshot_id"`
		IndexText  string `json:"last_included_index"`
		TermText   string `json:"last_included_term"`
		OffsetText string `json:"offset"`
		TotalText  string `json:"total_bytes"`
		Data       []byte `json:"data_b64"`
		Done       bool   `json:"done"`
	}
	_ = json.Unmarshal(req.Bytes(), &b)
	index, _ := parseChunkUint(b.IndexText)
	term, _ := parseChunkUint(b.TermText)
	offset, _ := parseChunkUint(b.OffsetText)
	total, _ := parseChunkUint(b.TotalText)
	env := req.Envelope()
	s.Fence(now, env.Term, epoch, env.From)
	if s.receipt.ID == "" {
		if offset != 0 {
			return ChunkReceipt{}
		}
		s.receipt = ChunkReceipt{ID: b.ID, Index: index, Term: term, Total: total}
		s.leader = env.From
		s.term = env.Term
		s.epoch = epoch
		s.last = now
	}
	if s.receipt.ID != b.ID {
		return ChunkReceipt{}
	}
	if s.receipt.Index != index || s.receipt.Term != term || s.receipt.Total != total {
		s.Reset()
		return ChunkReceipt{}
	}
	next := uint64(len(s.data))
	end := offset + uint64(len(b.Data))
	if offset > next {
		return ChunkReceipt{Next: next}
	}
	if offset < next {
		if end > next || !bytes.Equal(s.data[int(offset):int(end)], b.Data) {
			s.Reset()
			return ChunkReceipt{}
		}
	} else {
		s.data = append(s.data, b.Data...)
	}
	s.last = now
	result := s.receipt
	result.Accepted = true
	result.Next = uint64(len(s.data))
	if !b.Done {
		return result
	}
	image, e := decodeChunkImage(c, s.data, b.ID, index, term)
	if e != nil {
		s.Reset()
		return ChunkReceipt{}
	}
	result.Image = image
	result.Ready = true
	return result
}

func parseChunkUint(s string) (uint64, error) { return strconv.ParseUint(s, 10, 64) }
func decodeChunkImage(c config.Config, raw []byte, id string, index, term uint64) ([]byte, error) {
	h := sha256.Sum256(raw)
	s, e := storageformat.DecodeSnapshot(raw)
	if e != nil {
		return nil, e
	}
	if hex.EncodeToString(h[:]) != id || s.Index != index || s.Term != term || s.ClusterID != c.ClusterID() || s.ConfigHash != c.Hash() {
		return nil, ErrBoundary
	}
	return bytes.Clone(raw), nil
}
