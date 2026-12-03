package server

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	klog "k8s.io/klog/v2"
	spec "sigs.k8s.io/container-object-storage-interface-spec"
)

func TestLoggingInterceptorDoesNotLogCredentials(t *testing.T) {
	state := klog.CaptureState()
	defer state.Restore()

	var logs bytes.Buffer
	klog.LogToStderr(false)
	klog.SetOutput(&logs)

	response := &spec.DriverGrantBucketAccessResponse{
		AccountId: "test-account",
		Credentials: map[string]*spec.CredentialDetails{
			"s3": {Secrets: map[string]string{
				"accessKeyID":     "test-access-key",
				"accessSecretKey": "test-secret-key",
				"otherSecret":     "test-other-secret",
			}},
		},
	}
	info := &grpc.UnaryServerInfo{FullMethod: "/cosi.v1alpha1.Provisioner/DriverGrantBucketAccess"}

	got, err := loggingInterceptor()(context.Background(), &spec.DriverGrantBucketAccessRequest{}, info,
		func(context.Context, interface{}) (interface{}, error) { return response, nil })
	klog.Flush()

	require.NoError(t, err)
	require.Same(t, response, got)
	require.Contains(t, logs.String(), "GRPC response")
	require.Contains(t, logs.String(), info.FullMethod)
	require.NotContains(t, logs.String(), "test-access-key")
	require.NotContains(t, logs.String(), "test-secret-key")
	require.NotContains(t, logs.String(), "test-other-secret")
}

func TestLoggingInterceptorLogsOtherResponses(t *testing.T) {
	state := klog.CaptureState()
	defer state.Restore()

	var logs bytes.Buffer
	klog.LogToStderr(false)
	klog.SetOutput(&logs)

	response := &spec.DriverCreateBucketResponse{BucketId: "test-bucket"}
	info := &grpc.UnaryServerInfo{FullMethod: "/cosi.v1alpha1.Provisioner/DriverCreateBucket"}

	got, err := loggingInterceptor()(context.Background(), &spec.DriverCreateBucketRequest{}, info,
		func(context.Context, interface{}) (interface{}, error) { return response, nil })
	klog.Flush()

	require.NoError(t, err)
	require.Same(t, response, got)
	require.Contains(t, logs.String(), "test-bucket")
}
