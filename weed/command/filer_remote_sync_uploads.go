package command

import (
	"sync"

	"github.com/seaweedfs/seaweedfs/weed/pb/filer_pb"
	"github.com/seaweedfs/seaweedfs/weed/pb/remote_pb"
	"github.com/seaweedfs/seaweedfs/weed/remote_storage"
	"google.golang.org/protobuf/proto"
)

// recentUploadsRemembered bounds the keys remembered at once, over two
// generations: when the current one is full it becomes the previous one, and
// the records of the one before go. A key dropped that way is kept on the
// remote when its delete carries no stamp, as it was before.
const recentUploadsRemembered = 1 << 16

// uploadTracker remembers, per remote key, the object this process last wrote
// there, until the key's delete or rename is done. A delete goes by it,
// because its event cannot be trusted to carry a stamp of that object:
//
//   - The filer refused the upload's stamp because the entry changed while the
//     upload was in flight (a failed IF_ENTRY_EQUAL). The event that changed
//     it usually uploads over the key and stamps it. When the entry is deleted
//     or renamed first (git writes a lock file, then renames or unlinks it
//     within milliseconds), that event uploads nothing, and the delete's event
//     carries no stamp of the object written.
//   - The stamp landed, but the delete went through another filer that had
//     not seen it yet: with several filers, the delete's event can carry the
//     entry as it was before the stamp.
//
// Without a stamp, deleteRemoteFileIfUnchanged cannot tell the object from one
// written over the key since and keeps it, and the copy outlives its entry for
// good. A lazy remote lookup then brings the deleted file back.
//
// The remembered entry describes the object this process wrote, so the delete
// removes it while it is still that object, and keeps anything written over it
// since. Events on one path are serialized, so the record and the events that
// use it are ordered. It lives in memory only: after a restart, a delete goes
// by its event's stamp, as before.
type uploadTracker struct {
	mu       sync.Mutex
	current  map[string]*filer_pb.RemoteEntry
	previous map[string]*filer_pb.RemoteEntry
}

func newUploadTracker() *uploadTracker {
	return &uploadTracker{current: map[string]*filer_pb.RemoteEntry{}}
}

var recentUploads = newUploadTracker()

func uploadKey(dest *remote_pb.RemoteStorageLocation) string {
	return remote_storage.FormatLocation(dest)
}

// remember records the object this process wrote at dest.
func (t *uploadTracker) remember(dest *remote_pb.RemoteStorageLocation, written *filer_pb.RemoteEntry) {
	if t == nil || dest == nil || written == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	key := uploadKey(dest)
	delete(t.previous, key)
	if _, ok := t.current[key]; !ok && len(t.current) >= recentUploadsRemembered/2 {
		t.previous, t.current = t.current, map[string]*filer_pb.RemoteEntry{}
	}
	t.current[key] = proto.Clone(written).(*filer_pb.RemoteEntry)
}

// forget drops dest's record: the key's delete is done, or the object went
// with a rename.
func (t *uploadTracker) forget(dest *remote_pb.RemoteStorageLocation) {
	if t == nil || dest == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	key := uploadKey(dest)
	delete(t.current, key)
	delete(t.previous, key)
}

// lookup returns dest's record, or nil.
//
// Call with t.mu held.
func (t *uploadTracker) lookup(dest *remote_pb.RemoteStorageLocation) *filer_pb.RemoteEntry {
	key := uploadKey(dest)
	if written, ok := t.current[key]; ok {
		return written
	}
	return t.previous[key]
}

// deleteStamp returns the stamp a delete of dest goes by: the object this
// process last wrote there when it remembers one, since that is what the key
// holds unless something was written over it since, and else the event's own
// stamp.
func (t *uploadTracker) deleteStamp(dest *remote_pb.RemoteStorageLocation, eventStamp *filer_pb.RemoteEntry) *filer_pb.RemoteEntry {
	if t == nil || dest == nil {
		return eventStamp
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if written := t.lookup(dest); written != nil {
		return written
	}
	return eventStamp
}

// remembered reports dest's record, for tests.
func (t *uploadTracker) remembered(dest *remote_pb.RemoteStorageLocation) *filer_pb.RemoteEntry {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lookup(dest)
}
