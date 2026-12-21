package util

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestMd5Sum(t *testing.T) {
	input := "don't hash passwords with md5"

	have, err := Md5SumString(input)
	if err != nil {
		t.Fatal("expected err to be nil")
	}

	want := "dd1f7fdb3466c0d09c2e839d1f1530f8"
	if have != want {
		t.Fatalf("expected: %s got: %s", want, have)
	}
}

func TestSha256SumStringEmpty(t *testing.T) {
	have, err := Sha256SumString("")
	if err != nil {
		t.Fatal("expected err to be nil")
	}

	want := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if have != want {
		t.Fatalf("expected: %s got: %s", want, have)
	}
}

func TestSha256SumString(t *testing.T) {
	have, err := Sha256SumString("grafana")
	if err != nil {
		t.Fatal("expected err to be nil")
	}

	sum := sha256.Sum256([]byte("grafana"))
	want := hex.EncodeToString(sum[:])
	if have != want {
		t.Fatalf("expected: %s got: %s", want, have)
	}
	if len(have) != 64 || have != strings.ToLower(have) {
		t.Fatalf("expected 64 lowercase hex characters, got: %s", have)
	}
}
