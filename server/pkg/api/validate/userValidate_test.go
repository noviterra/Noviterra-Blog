package validate

import "testing"

func TestValidateUserInfoAllowsDefaultProfileFields(t *testing.T) {
	validator := NewUserValidate(nil)
	info, err := validator.ValidateUserInfo(&InputValidateUserInfo{
		Age:              0,
		Name:             "admin001",
		Gender:           0,
		SelfIntroduction: "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if info.Age != 0 || info.Name != "admin001" || info.SelfIntroduction != "" {
		t.Fatalf("unexpected normalized info: %+v", info)
	}
}
