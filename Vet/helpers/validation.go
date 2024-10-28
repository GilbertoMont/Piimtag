package helpers

import (
	"github.com/bufbuild/protovalidate-go"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func Validation(req protoreflect.ProtoMessage) error {
	v, err := protovalidate.New()
	if err != nil {
		return err
	}
	// Validate
	if err = v.Validate(req); err != nil {
		return err
	}

	return nil
}
