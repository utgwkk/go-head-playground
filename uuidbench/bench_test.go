package uuidbench

import (
	"testing"
	stduuid "uuid"

	gofrsuuid "github.com/gofrs/uuid/v5"
	googleuuid "github.com/google/uuid"
)

func BenchmarkNewUUID(b *testing.B) {
	b.Run("gofrs uuid", func(b *testing.B) {
		for range b.N {
			_, _ = gofrsuuid.NewV7()
		}
	})
	b.Run("google uuid", func(b *testing.B) {
		for range b.N {
			_, _ = googleuuid.NewV7()
		}
	})
	b.Run("standard uuid", func(b *testing.B) {
		for range b.N {
			_ = stduuid.NewV7()
		}
	})
}

func BenchmarkParseUUID(b *testing.B) {
	b.Run("gofrs uuid", func(b *testing.B) {
		input := []byte("550e8400-e29b-41d4-a716-446655440000")
		b.ResetTimer()
		for range b.N {
			_, _ = gofrsuuid.FromBytes(input)
		}
	})
	b.Run("google uuid", func(b *testing.B) {
		input := []byte("550e8400-e29b-41d4-a716-446655440000")
		b.ResetTimer()
		for range b.N {
			_, _ = googleuuid.FromBytes(input)
		}
	})
	b.Run("standard uuid", func(b *testing.B) {
		input := "550e8400-e29b-41d4-a716-446655440000"
		b.ResetTimer()
		for range b.N {
			_, _ = stduuid.Parse(input)
		}
	})
}
