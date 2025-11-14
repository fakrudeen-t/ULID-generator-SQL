package common

import (
	"io"
	"math/rand"
	"sync"
	"time"

	"github.com/oklog/ulid"
)

var (
	lockedEntropy = struct {
		sync.Mutex
		io.Reader
	}{
		sync.Mutex{}, ulid.Monotonic(rand.New(rand.NewSource(time.Now().UTC().UnixNano())), 0),
	}

	ULIDMustNew = ulid.MustNew
)

// NewULID put ULID in service level instead of in repo level like updateAt because ULID is part of service logic and
// should be recognized by the service, and it will be used by service and frontend, therefore it should be handled by service.
func NewULID() ulid.ULID {
	lockedEntropy.Lock()
	defer lockedEntropy.Unlock()

	return ULIDMustNew(ulid.Now(), lockedEntropy)
}
