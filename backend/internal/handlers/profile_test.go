package handlers

import (
	"strings"
	"testing"
)

func TestDecodeProfileUpdateRejectsProtectedFields(t *testing.T) {
	for _, field := range []string{
		"id",
		"username",
		"email",
		"password_hash",
		"role",
		"is_verified",
		"avatar_url",
	} {
		t.Run(field, func(t *testing.T) {
			body := `{"full_name":"Updated Name","bio":"Hello","` + field + `":"changed"}`
			if _, err := decodeProfileUpdate(strings.NewReader(body)); err == nil {
				t.Fatalf("decodeProfileUpdate accepted protected field %q", field)
			}
		})
	}
}

func TestValidateProfileUpdateTrimsAndValidatesEditableFields(t *testing.T) {
	valid := updateProfileRequest{FullName: "  Alex Student  ", Bio: "  Hello campus  "}
	if message := validateProfileUpdate(&valid); message != "" {
		t.Fatalf("validateProfileUpdate() = %q, want valid profile", message)
	}
	if valid.FullName != "Alex Student" || valid.Bio != "Hello campus" {
		t.Fatalf("validateProfileUpdate() did not trim values: %#v", valid)
	}

	cases := []struct {
		name string
		req  updateProfileRequest
		want string
	}{
		{name: "short name", req: updateProfileRequest{FullName: "A"}},
		{name: "long name", req: updateProfileRequest{FullName: strings.Repeat("a", 101)}},
		{name: "long bio", req: updateProfileRequest{FullName: "Alex Student", Bio: strings.Repeat("a", 501)}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if message := validateProfileUpdate(&testCase.req); message == "" {
				t.Fatal("validateProfileUpdate() accepted invalid profile")
			}
		})
	}
}
