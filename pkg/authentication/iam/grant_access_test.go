package iam

import (
	"context"
	"errors"
	"testing"

	awsiam "github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/cloudian/cloudian-cosi-driver/pkg/clients/iam"
	"github.com/stretchr/testify/require"
)

func TestGetPolicyUsesDefault(t *testing.T) {
	policy, err := getPolicy("bucket", nil, nil)
	require.NoError(t, err)
	require.Equal(t, defaultPolicy("bucket"), policy)

	policy, err = getPolicy("bucket", []string{}, nil)
	require.NoError(t, err)
	require.NotEqual(t, defaultPolicy("bucket"), policy)
}

func TestGrantBucketAccess(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		expectedError bool
	}{
		{
			name:          "grant_bucket_access_success",
			expectedError: false,
		},
		{
			name:          "grant_bucket_access_existing_user",
			expectedError: false,
		},
		{
			name:          "grant_bucket_access_create_user_fail",
			expectedError: true,
		},
		{
			name:          "grant_bucket_access_create_policy_fail",
			expectedError: true,
		},
		{
			name:          "grant_bucket_access_create_access_keys_fail",
			expectedError: true,
		},
	}

	client := iam.ClientMock{}
	bucketActions := []string{"s3:ListBucket"}
	objectActions := []string{"s3:GetObject", "s3:GetObjectVersion", "s3:PutObject", "s3:DeleteObject", "s3:DeleteObjectVersion"}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			accessKey, secretKey, err := GrantBucketAccess(context.TODO(), client, tc.name, "mockBucketID", bucketActions, objectActions)

			if tc.expectedError {
				require.ErrorContains(t, err, tc.name)
			} else {
				require.NoError(t, err)
				require.Equal(t, accessKey, "mockAccessKey")
				require.Equal(t, secretKey, "mockSecretKey")
			}
		})
	}
}

type rotatingClient struct {
	iam.ClientMock
	deleteErr error
	deleted   bool
	created   bool
}

func (client *rotatingClient) DeleteAccessKey(_ context.Context, _ *awsiam.DeleteAccessKeyInput, _ ...func(*awsiam.Options)) (*awsiam.DeleteAccessKeyOutput, error) {
	client.deleted = true
	return &awsiam.DeleteAccessKeyOutput{}, client.deleteErr
}

func (client *rotatingClient) CreateAccessKey(ctx context.Context, input *awsiam.CreateAccessKeyInput, options ...func(*awsiam.Options)) (*awsiam.CreateAccessKeyOutput, error) {
	client.created = true
	return client.ClientMock.CreateAccessKey(ctx, input, options...)
}

func TestGrantRetryRotatesAccessKeys(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "delete fails"}[fail], func(t *testing.T) {
			client := &rotatingClient{}
			if fail {
				client.deleteErr = errors.New("delete failed")
			}
			_, _, err := GrantBucketAccess(context.Background(), client, "grant_bucket_access_existing_user", "bucket",
				[]string{"s3:ListBucket"}, []string{"s3:GetObject"})
			require.True(t, client.deleted)
			if fail {
				require.ErrorContains(t, err, "delete failed")
				require.False(t, client.created)
			} else {
				require.NoError(t, err)
				require.True(t, client.created)
			}
		})
	}
}
