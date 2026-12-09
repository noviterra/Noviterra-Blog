package response

import (
	"context"
	"errors"
	"testing"

	"Noviterra/server/pkg/shared/errcode"
)

func TestHTTPErrorEnvelope(t *testing.T) {
	err := errors.New("sensitive data")
	for _, tc := range []struct {
		err          error
		status, code int
	}{
		{InvalidHTTPRequest(err), errcode.InvalidParam, errcode.InvalidRequest},
		{err, errcode.InternalError, errcode.ServerFailure},
	} {
		status, value := httpError(context.Background(), tc.err)
		resp := value.(httpErrorResponse)
		if status != tc.status || resp.Status != status || resp.Code != tc.code || resp.Message == err.Error() {
			t.Fatalf("unexpected error envelope: %d %+v", status, resp)
		}
	}
}
