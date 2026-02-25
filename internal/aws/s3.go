package aws

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func EnsureBucket(bucketName string, desiredPolicy string) error {
	cfg, _ := config.LoadDefaultConfig(context.TODO())
	client := s3.NewFromConfig(cfg)

	_, err := client.HeadBucket(context.TODO(), &s3.HeadBucketInput{
		Bucket: &bucketName,
	})
	if err != nil {
		_, err = client.CreateBucket(context.TODO(), &s3.CreateBucketInput{
			Bucket: &bucketName,
		})
		if err != nil {
			return err
		}
	}

	// Drift detection: compare bucket policy
	policyOut, _ := client.GetBucketPolicy(context.TODO(), &s3.GetBucketPolicyInput{
		Bucket: &bucketName,
	})

	if policyOut != nil && policyOut.Policy != nil {
		var current map[string]interface{}
		var desired map[string]interface{}
		json.Unmarshal([]byte(*policyOut.Policy), &current)
		json.Unmarshal([]byte(desiredPolicy), &desired)

		if string(*policyOut.Policy) == desiredPolicy {
			return nil
		}
	}

	_, err = client.PutBucketPolicy(context.TODO(), &s3.PutBucketPolicyInput{
		Bucket: &bucketName,
		Policy: &desiredPolicy,
	})

	return err
}