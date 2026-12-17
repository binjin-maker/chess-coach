package app

import "testing"

func TestVersions(t *testing.T) {
	if CompareVersions("1.1.0", "1.0.9") != 1 || CompareVersions("1.1.0", "1.1.0") != 0 || CompareVersions("1.2", "1.10.0") != -1 || CompareVersions("v2.0.1", "2.0.0") != 1 {
		t.Fatal("compare")
	}
	if CleanVersion([]byte("1.2.3\n")) != "1.2.3" {
		t.Fatal("clean")
	}
	data := []byte("xxKBVERSION:zz ... KBVERSION:\x00 ... KBVERSION:1.4.2:END yy")
	if v := FindVersionMark(data); v != "1.4.2" {
		t.Fatalf("mark %q", v)
	}
	if FindVersionMark([]byte("nothing")) != "" {
		t.Fatal("none")
	}
}
