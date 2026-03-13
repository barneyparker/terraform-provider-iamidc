package tags

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type Tags map[string]string

func FromFramework(ctx context.Context, fw types.Map) Tags {
	if fw.IsNull() || fw.Elements() == nil {
		return nil
	}

	result := make(Tags)
	for k, v := range fw.Elements() {
		strVal, ok := v.(types.String)
		if !ok {
			continue
		}
		result[k] = strVal.ValueString()
	}

	return result
}

func ToFramework(ctx context.Context, tags Tags) types.Map {
	if len(tags) == 0 {
		return types.MapNull(types.StringType)
	}

	elems := make(map[string]attr.Value)
	for k, v := range tags {
		elems[k] = types.StringValue(v)
	}

	return types.MapValueMust(types.StringType, elems)
}

func Merge(resourceTags, defaultTags Tags) Tags {
	result := make(Tags)

	for k, v := range defaultTags {
		result[k] = v
	}

	for k, v := range resourceTags {
		result[k] = v
	}

	return result
}
