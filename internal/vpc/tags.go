package vpc

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// tagValue is intentionally duplicated in package report rather than shared:
// it's a trivial, stateless lookup, and sharing it isn't worth making either
// package depend on a third one (or on each other) for six lines of code.
func tagValue(tags []types.Tag, key string) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == key {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}
