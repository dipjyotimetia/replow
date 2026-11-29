package pushspike

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Receipt is the sanitized durable record: identifiers and a payload digest
// and length only. Raw payload bytes are never stored.
type Receipt struct {
	LogicalKey      string `json:"logical_key"`
	MessageID       string `json:"message_id"`
	Subscription    string `json:"subscription"`
	OrderingKey     string `json:"ordering_key,omitempty"`
	PublishTime     string `json:"publish_time,omitempty"`
	DeliveryAttempt int    `json:"delivery_attempt"`
	DataLen         int    `json:"data_len"`
	DataSHA256      string `json:"data_sha256"`
}

type Store interface {
	// Commit durably records the logical event (once) and this observation.
	// It returns dup=true if the logical event already existed.
	Commit(Receipt) (dup bool, err error)
}

type FileStore struct{ dir string }

func NewFileStore(dir string) *FileStore {
	for _, d := range []string{"tmp", "logical", "obs"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			panic(err)
		}
	}
	return &FileStore{dir: dir}
}

func LogicalKey(subscription, messageID string) string {
	s := sha256.Sum256([]byte(subscription + "\x00" + messageID))
	return hex.EncodeToString(s[:])
}

func syncDir(p string) error {
	d, err := os.Open(p)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// writeDurable writes bytes to tmp, fsyncs, then links/renames into place and
// fsyncs the parent. If exclusive, an existing target yields os.ErrExist.
func (s *FileStore) writeDurable(sub, name string, b []byte, exclusive bool) error {
	tmp, err := os.CreateTemp(filepath.Join(s.dir, "tmp"), "w-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	final := filepath.Join(s.dir, sub, name)
	if exclusive {
		if err := os.Link(tmp.Name(), final); err != nil {
			return err
		}
	} else if err := os.Rename(tmp.Name(), final); err != nil {
		return err
	}
	return syncDir(filepath.Join(s.dir, sub))
}

func (s *FileStore) Commit(r Receipt) (bool, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	dup := false
	if err := s.writeDurable("logical", r.LogicalKey+".json", b, true); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return false, err
		}
		dup = true
	}
	var rnd [8]byte
	rand.Read(rnd[:])
	if err := s.writeDurable("obs", r.LogicalKey+"-"+hex.EncodeToString(rnd[:])+".json", b, false); err != nil {
		return false, err
	}
	return dup, nil
}

func (s *FileStore) count(sub string) int {
	e, _ := os.ReadDir(filepath.Join(s.dir, sub))
	return len(e)
}

func (s *FileStore) LogicalCount() int     { return s.count("logical") }
func (s *FileStore) ObservationCount() int { return s.count("obs") }
