package data

import "testing"

func TestTwoFactorRepoGenerateBackupCodesLength(t *testing.T) {
	repo := &twoFactorRepo{}
	codes, err := repo.GenerateBackupCodes(32)
	if err != nil {
		t.Fatalf("GenerateBackupCodes returned error: %v", err)
	}
	if len(codes) != 32 {
		t.Fatalf("expected 32 codes, got %d", len(codes))
	}
	for i, code := range codes {
		if len(code) != 8 {
			t.Fatalf("code[%d] = %q, expected 8 digits", i, code)
		}
		for _, ch := range code {
			if ch < '0' || ch > '9' {
				t.Fatalf("code[%d] = %q contains non-digit character %q", i, code, ch)
			}
		}
	}
}
