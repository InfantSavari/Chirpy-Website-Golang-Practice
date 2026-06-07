package auth

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeandValidate(t *testing.T) {
	secret := "my-secret"
	userId := uuid.New()

	token, err := MakeJWT(userId, secret, time.Hour)

	if err != nil {
		t.Fatal("error in token generation")
	}

	gotId, er := ValidateJWT(token, secret)
	if er != nil {
		t.Fatal("error in validation")
	}
	if gotId != userId {
		t.Fatal("not the user")
	}
	fmt.Println("Okay")
}
