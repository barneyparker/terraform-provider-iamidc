package tags

import (
	"context"
)

type contextKey string

const defaultTagsKey contextKey = "defaultTags"

type DefaultTags struct {
	Tags map[string]string
}

func WithDefaultTags(ctx context.Context, defaultTags map[string]string) context.Context {
	return context.WithValue(ctx, defaultTagsKey, DefaultTags{Tags: defaultTags})
}

func DefaultTagsFromContext(ctx context.Context) (map[string]string, bool) {
	val := ctx.Value(defaultTagsKey)
	if val == nil {
		return nil, false
	}

	defaultTags, ok := val.(DefaultTags)
	if !ok {
		return nil, false
	}

	return defaultTags.Tags, true
}
