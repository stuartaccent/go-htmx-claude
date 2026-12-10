package auth

import "testing"

func TestPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correct horse battery") {
		t.Error("right password refused")
	}
	if CheckPassword(hash, "wrong horse battery") {
		t.Error("wrong password accepted")
	}
	if CheckPassword("", "correct horse battery") {
		t.Error("no hash accepted")
	}
}
