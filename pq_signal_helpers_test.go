package whatsmeow

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/polymorfa/libsignal-protocol-go/ecc"
	"github.com/polymorfa/libsignal-protocol-go/keys/identity"
	"github.com/polymorfa/libsignal-protocol-go/keys/prekey"
	"github.com/polymorfa/libsignal-protocol-go/util/optional"

	waBinary "github.com/nocodeleaks/whatsfuck/binary"
	"github.com/nocodeleaks/whatsfuck/store"
	"github.com/nocodeleaks/whatsfuck/types"
	"github.com/nocodeleaks/whatsfuck/util/keys"
)

// memSignalStore keeps the Signal state needed for a real prekey exchange in memory.
type memSignalStore struct {
	store.NoopStore
	lock       sync.Mutex
	sessions   map[string][]byte
	identities map[string][32]byte
	preKeys    map[uint32]*keys.PreKey
	nextPreKey uint32
}

func newMemSignalStore() *memSignalStore {
	return &memSignalStore{
		sessions:   make(map[string][]byte),
		identities: make(map[string][32]byte),
		preKeys:    make(map[uint32]*keys.PreKey),
		nextPreKey: 1,
	}
}

func (m *memSignalStore) MigratePNToLID(_ context.Context, pn, lid types.JID) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	prefix := pn.SignalAddressUser() + ":"
	replacement := lid.SignalAddressUser() + ":"
	for address, record := range m.sessions {
		if strings.HasPrefix(address, prefix) {
			m.sessions[replacement+strings.TrimPrefix(address, prefix)] = record
			delete(m.sessions, address)
		}
	}
	for address, identity := range m.identities {
		if strings.HasPrefix(address, prefix) {
			m.identities[replacement+strings.TrimPrefix(address, prefix)] = identity
			delete(m.identities, address)
		}
	}
	return nil
}

func (m *memSignalStore) PutIdentity(_ context.Context, address string, key [32]byte) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.identities[address] = key
	return nil
}

func (m *memSignalStore) IsTrustedIdentity(context.Context, string, [32]byte) (bool, error) {
	return true, nil
}

func (m *memSignalStore) GetSession(_ context.Context, address string) ([]byte, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	return m.sessions[address], nil
}

func (m *memSignalStore) HasSession(_ context.Context, address string) (bool, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	_, ok := m.sessions[address]
	return ok, nil
}

func (m *memSignalStore) GetManySessions(_ context.Context, addresses []string) (map[string][]byte, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	out := make(map[string][]byte, len(addresses))
	for _, addr := range addresses {
		out[addr] = m.sessions[addr]
	}
	return out, nil
}

func (m *memSignalStore) PutSession(_ context.Context, address string, sess []byte) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.sessions[address] = sess
	return nil
}

func (m *memSignalStore) PutManySessions(_ context.Context, sessions map[string][]byte) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	for addr, sess := range sessions {
		m.sessions[addr] = sess
	}
	return nil
}

func (m *memSignalStore) DeleteSession(_ context.Context, address string) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.sessions, address)
	return nil
}

func (m *memSignalStore) GenOnePreKey(context.Context) (*keys.PreKey, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	key := keys.NewPreKey(m.nextPreKey)
	m.preKeys[key.KeyID] = key
	m.nextPreKey++
	return key, nil
}

func (m *memSignalStore) GetPreKey(_ context.Context, id uint32) (*keys.PreKey, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	return m.preKeys[id], nil
}

func (m *memSignalStore) RemovePreKey(_ context.Context, id uint32) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.preKeys, id)
	return nil
}

func (m *memSignalStore) sessionAddresses() []string {
	m.lock.Lock()
	defer m.lock.Unlock()
	out := make([]string, 0, len(m.sessions))
	for addr := range m.sessions {
		out = append(out, addr)
	}
	slices.Sort(out)
	return out
}

func newSignalTestDevice(id types.JID, lids store.LIDStore) (*store.Device, *memSignalStore) {
	identityKey := keys.NewKeyPair()
	mem := newMemSignalStore()
	device := &store.Device{
		NoiseKey:       keys.NewKeyPair(),
		IdentityKey:    identityKey,
		SignedPreKey:   identityKey.CreateSignedPreKey(1),
		RegistrationID: 4321,
		ID:             &id,
		LIDs:           lids,
	}
	device.SetAllStores(mem)
	return device, mem
}

func signalTestBundle(t *testing.T, device *store.Device, deviceID uint32) *prekey.Bundle {
	t.Helper()
	preKey, err := device.PreKeys.GenOnePreKey(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return prekey.NewBundle(device.RegistrationID, deviceID,
		optional.NewOptionalUint32(preKey.KeyID), device.SignedPreKey.KeyID,
		ecc.NewDjbECPublicKey(*preKey.Pub), ecc.NewDjbECPublicKey(*device.SignedPreKey.Pub), *device.SignedPreKey.Signature,
		identity.NewKey(ecc.NewDjbECPublicKey(*device.IdentityKey.Pub)))
}

type sentNodes struct {
	mu    sync.Mutex
	nodes []*waBinary.Node
}

func (s *sentNodes) hook(payload []byte) error {
	unpacked, err := waBinary.Unpack(payload)
	if err != nil {
		return err
	}
	node, err := waBinary.Unmarshal(unpacked)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.nodes = append(s.nodes, node)
	s.mu.Unlock()
	return nil
}

func (s *sentNodes) tags() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, n := range s.nodes {
		out = append(out, n.Tag+":"+n.AttrGetter().OptionalString("type"))
	}
	return out
}
