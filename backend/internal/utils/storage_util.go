package utils

import (
	"context"
	"errors"
	"fmt"
	"io"

	"cloud.google.com/go/storage"
)

var ErrObjectMissing = errors.New("object missing")

// Store is one private bucket. Object names are always built from the verified uid.
type Store struct {
	bucket *storage.BucketHandle
}

func NewStore(ctx context.Context, bucket string) (*Store, error) {
	c, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage client: %w", err)
	}
	return &Store{bucket: c.Bucket(bucket)}, nil
}

func objectName(uid, id, kind string) string { return "looks/" + uid + "/" + id + "/" + kind + ".jpg" }

func (s *Store) Put(ctx context.Context, uid, id, kind string, jpeg []byte) error {
	w := s.bucket.Object(objectName(uid, id, kind)).NewWriter(ctx)
	w.ContentType = "image/jpeg"
	if _, err := w.Write(jpeg); err != nil {
		_ = w.Close()
		return err
	}
	return w.Close()
}

func (s *Store) Get(ctx context.Context, uid, id, kind string) ([]byte, error) {
	r, err := s.bucket.Object(objectName(uid, id, kind)).NewReader(ctx)
	if errors.Is(err, storage.ErrObjectNotExist) {
		return nil, ErrObjectMissing
	}
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 4<<20))
}

// DeleteLook removes both images of a look. Missing objects are not an error.
func (s *Store) DeleteLook(ctx context.Context, uid, id string) error {
	for _, kind := range []string{"snapshot", "render"} {
		err := s.bucket.Object(objectName(uid, id, kind)).Delete(ctx)
		if err != nil && !errors.Is(err, storage.ErrObjectNotExist) {
			return err
		}
	}
	return nil
}
