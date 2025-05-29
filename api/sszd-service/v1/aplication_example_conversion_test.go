package v1

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConvert_url_Values_To_v1_ApplicationExampleListOptions(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  ApplicationExampleListOptions
	}{
		{
			name:  "source",
			query: "source=Province",
			want:  ApplicationExampleListOptions{Source: ApplicationProvince},
		},
		{
			name:  "name",
			query: "name=hello",
			want:  ApplicationExampleListOptions{Name: "hello"},
		},
		{
			name:  "status",
			query: "status=ReportAuditing",
			want:  ApplicationExampleListOptions{Status: ApplicationReportAuditing},
		},
		{
			name:  "department_id",
			query: "department_id=DEPARTMENT_ID",
			want:  ApplicationExampleListOptions{DepartmentID: "DEPARTMENT_ID"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := url.ParseQuery(tt.query)
			require.NoError(t, err, "parse query string")

			var got ApplicationExampleListOptions
			require.NoError(t, Convert_url_Values_To_v1_ApplicationExampleListOptions(&v, &got), "convert")

			require.Equal(t, tt.want, got)
		})
	}
}
