package clients

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/require"
)

func TestErrorCodeFromS3(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		status    int
		create    bool
		getPolicy bool
	}{
		{name: "modeled existing bucket", code: "BucketAlreadyOwnedByYou", status: http.StatusConflict, create: true},
		{name: "missing bucket", code: "NoSuchBucket", status: http.StatusNotFound},
		{name: "unmodeled missing policy", code: "NoSuchBucketPolicy", status: http.StatusNotFound, getPolicy: true},
		{name: "access denied", code: "AccessDenied", status: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(tc.status)
				fmt.Fprintf(w, "<Error><Code>%s</Code><Message>backend error</Message></Error>", tc.code)
			}))
			defer server.Close()

			client := s3.New(s3.Options{
				Region: "test", Credentials: aws.AnonymousCredentials{}, BaseEndpoint: &server.URL,
				UsePathStyle: true, RetryMaxAttempts: 1, HTTPClient: server.Client(),
			})
			var err error
			if tc.create {
				_, err = client.CreateBucket(context.Background(), &s3.CreateBucketInput{Bucket: aws.String("bucket")})
			} else if tc.getPolicy {
				_, err = client.GetBucketPolicy(context.Background(), &s3.GetBucketPolicyInput{Bucket: aws.String("bucket")})
			} else {
				_, err = client.DeleteBucket(context.Background(), &s3.DeleteBucketInput{Bucket: aws.String("bucket")})
			}
			require.Error(t, err)
			if tc.create {
				var modeled *types.BucketAlreadyOwnedByYou
				require.ErrorAs(t, err, &modeled)
			}
			code, ok := ErrorCode(fmt.Errorf("wrapped: %w", err))
			require.True(t, ok)
			require.Equal(t, tc.code, code)
		})
	}

	_, ok := ErrorCode(errors.New("NoSuchBucket"))
	require.False(t, ok)
	_, ok = ErrorCode(nil)
	require.False(t, ok)
}
