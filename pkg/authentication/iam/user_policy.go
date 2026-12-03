package iam

import (
	"encoding/json"
	"fmt"
)

func defaultPolicy(bucket string) string {
	return fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Action": [
					"s3:GetObject",
					"s3:GetObjectVersion",
					"s3:PutObject",
					"s3:DeleteObject",
					"s3:DeleteObjectVersion",
					"s3:ListBucket"
				],
				"Resource": [
					"arn:aws:s3:::%s",
					"arn:aws:s3:::%s/*"
				]
			}
		]
	}`, bucket, bucket)
}

func getPolicy(bucket string, bucketActions, objectActions []string) (string, error) {
	if bucketActions == nil && objectActions == nil {
		return defaultPolicy(bucket), nil
	}

	actions := append(append([]string(nil), objectActions...), bucketActions...)

	actionJSON, err := json.Marshal(actions)
	if err != nil {
		return "", fmt.Errorf("failed to serialize S3 actions: %w", err)
	}

	return fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [{
			"Effect": "Allow",
			"Action": %s,
			"Resource": ["arn:aws:s3:::%s", "arn:aws:s3:::%s/*"]
		}]
	}`, actionJSON, bucket, bucket), nil
}
