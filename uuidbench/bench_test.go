package uuidbench

import (
	"testing"
	stduuid "uuid"
	gofrsuuid "github.com/gofrs/uuid/v5"
)

func BenchmarkUUID(b *testing.B) {
	b.Run("gofrs uuid", func(b *testing.B) {
		for range b.N {
			_, _ = gofrsuuid.NewV7()
		}
	})
	b.Run("standard uuid", func(b *testing.B) {
		for range b.N {
			_ = stduuid.NewV7()
		}
	})
}
