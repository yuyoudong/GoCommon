package v1

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListOptions_UnmarshalQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  *ListOptions
	}{
		{
			name:  "example",
			query: "offset=2&limit=1024&sort=created_at&direction=desc",
			want: &ListOptions{
				Offset:    2,
				Limit:     1024,
				Sort:      "created_at",
				Direction: Descending,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := url.ParseQuery(tt.query)
			require.NoError(t, err)

			opts := &ListOptions{}
			require.NoError(t, opts.UnmarshalQuery(data))

			assert.Equal(t, tt.want, opts)
		})
	}
}
