package leader

import (
	"context"
	"time"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func AcquireOrRenewLock(tableName, lockID string, ttl int64) error {
	cfg, _ := config.LoadDefaultConfig(context.TODO())
	client := dynamodb.NewFromConfig(cfg)

	expiry := time.Now().Unix() + ttl

	_, err := client.PutItem(context.TODO(), &dynamodb.PutItemInput{
		TableName: &tableName,
		ConditionExpression: strPtr("attribute_not_exists(LockID) OR Expiry < :now"),
	})
	return err
}

func strPtr(s string) *string { return &s }