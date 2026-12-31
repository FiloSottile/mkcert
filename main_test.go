package main

import "testing"

func TestStoreEnabled(t *testing.T) {
	cases := []struct {
		env   string
		store string
		want  bool
	}{
		{"", "system", true},
		{"system,java", "java", true},
		{"system, java", "java", true},
		{" SYSTEM , JAVA ", "system", true},
		{"java", "nss", false},
	}
	for _, tc := range cases {
		t.Setenv("TRUST_STORES", tc.env)
		if got := storeEnabled(tc.store); got != tc.want {
			t.Errorf("TRUST_STORES=%q storeEnabled(%q) = %v, want %v", tc.env, tc.store, got, tc.want)
		}
	}
}
