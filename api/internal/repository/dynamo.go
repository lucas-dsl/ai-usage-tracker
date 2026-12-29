package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lucas-dsl/ai-usage-tracker/api/internal/service"
)

type Store struct {
	Client *dynamodb.Client
	Table  string
}

func (s Store) Save(ctx context.Context, event service.Event) error {
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return err
	}
	item["timestamp_event_id"] = &types.AttributeValueMemberS{Value: event.Timestamp + "#" + event.EventID}
	_, err = s.Client.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(s.Table), Item: item})
	return err
}

func (s Store) Health(ctx context.Context) error {
	_, err := s.Client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(s.Table)})
	return err
}
