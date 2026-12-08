package vm

import (
	"errors"
	"testing"
)

func TestSendEmailMessageNullArgument(t *testing.T) {
	for _, api := range []string{"53.0", "54.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions("Messaging.sendEmailMessage(null);", CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = New(nil).Execute(program)
			var fault *RuntimeError
			if !errors.As(err, &fault) || fault.Type != "System.UnexpectedException" || fault.ExceptionMessage() != "Draft Email not enabled." {
				t.Fatalf("sendEmailMessage(null) returned %v", err)
			}
		})
	}
}
