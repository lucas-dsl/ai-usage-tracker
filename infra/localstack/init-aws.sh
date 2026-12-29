#!/bin/sh
set -eu

if awslocal dynamodb describe-table --table-name "$DYNAMODB_TABLE" >/dev/null 2>&1; then
  exit 0
fi

awslocal dynamodb create-table \
  --table-name "$DYNAMODB_TABLE" \
  --attribute-definitions AttributeName=developer_id,AttributeType=S AttributeName=timestamp_event_id,AttributeType=S \
  --key-schema AttributeName=developer_id,KeyType=HASH AttributeName=timestamp_event_id,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
