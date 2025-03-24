package v1

import (
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorDimensionalRuleListOptions_UnmarshalQuery(t *testing.T) {
	tests := []struct {
		name    string
		data    url.Values
		want    IndicatorDimensionalRuleListOptions
		wantErr require.ErrorAssertionFunc
	}{
		{
			name:    "unspecified",
			want:    IndicatorDimensionalRuleListOptions{},
			wantErr: require.NoError,
		},
		{
			name:    "specified indicator id",
			data:    url.Values{"indicator_id": []string{"00000000-0000-0000-1111-000000000000"}},
			want:    IndicatorDimensionalRuleListOptions{IndicatorID: uuid.MustParse("00000000-0000-0000-1111-000000000000")},
			wantErr: require.NoError,
		},
		{
			name: "specified multi indicator ids",
			data: url.Values{"indicator_id": []string{
				"00000000-0000-0000-1111-000000000000",
				"00000000-0000-0000-2222-000000000000",
				"00000000-0000-0000-3333-000000000000",
			}},
			want:    IndicatorDimensionalRuleListOptions{IndicatorID: uuid.MustParse("00000000-0000-0000-3333-000000000000")},
			wantErr: require.NoError,
		},
		{
			name:    "invalid indicator id",
			data:    url.Values{"indicator_id": []string{"00000000-0000-0000-xxxx-000000000000"}},
			wantErr: require.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts IndicatorDimensionalRuleListOptions
			tt.wantErr(t, opts.UnmarshalQuery(tt.data))
			assert.Equal(t, tt.want, opts)
		})
	}
}
