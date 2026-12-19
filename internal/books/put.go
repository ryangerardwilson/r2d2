package books

import (
	"context"

	"github.com/ryangerardwilson/nebula/s3"
)

func putFile(local, key string) error {
	return s3.Put(context.Background(), local, bucket, key)
}
