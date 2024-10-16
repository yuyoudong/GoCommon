package v1

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTimestampUnixMilli(t *testing.T) {
	var (
		time_2024_0820_1734 = time.Date(2024, 8, 20, 17, 34, 0, 0, time.Local)
		time_1543_0529_0800 = time.Date(1543, 5, 29, 8, 0, 0, 0, time.Local)
	)
	type args struct {
		t time.Time
	}
	tests := []struct {
		time time.Time
	}{
		{time: time_2024_0820_1734},
		{time: time_1543_0529_0800},
	}
	for _, tt := range tests {
		t.Run(tt.time.Format(time.RFC3339), func(t *testing.T) {
			want := TimestampUnixMilli{Time: tt.time}
			got := NewTimestampUnixMilli(tt.time)
			assert.Equal(t, want, got)
		})
	}
}

func TestTimestampUnixMilli_IsZero(t *testing.T) {
	tests := []struct {
		name   string
		time   *TimestampUnixMilli
		assert assert.BoolAssertionFunc
	}{
		{
			name:   "unset",
			assert: assert.True,
		},
		{
			name:   "zero",
			time:   &TimestampUnixMilli{Time: time.Time{}},
			assert: assert.True,
		},
		{
			name:   "non zero",
			time:   &TimestampUnixMilli{Time: time.Date(1543, 5, 29, 8, 0, 0, 0, time.Local)},
			assert: assert.False,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.assert(t, tt.time.IsZero())
		})
	}
}

func TestTimestampUnixMilli_UnmarshalJSON(t *testing.T) {
	type fields struct {
		Time time.Time
	}
	type args struct {
		b []byte
	}
	tests := []struct {
		data string
		time *TimestampUnixMilli
		want *TimestampUnixMilli
	}{
		{
			data: "null",
			time: &TimestampUnixMilli{Time: time.Date(1543, 5, 29, 8, 0, 0, 0, time.Local)},
			want: &TimestampUnixMilli{},
		},
		{
			data: "1724147261123",
			time: &TimestampUnixMilli{Time: time.Date(1543, 5, 29, 8, 0, 0, 0, time.Local)},
			want: &TimestampUnixMilli{Time: time.Date(2024, 8, 20, 17, 47, 41, 123000000, time.Local)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.data, func(t *testing.T) {
			if err := json.Unmarshal([]byte(tt.data), tt.time); err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tt.want, tt.time)
		})
	}
}

func TestTimestampUnixMilli_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		time TimestampUnixMilli
		want []byte
	}{
		{
			name: "null",
			time: TimestampUnixMilli{},
			want: []byte(`null`),
		},
		{
			name: "1724147261123",
			time: TimestampUnixMilli{Time: time.Date(2024, 8, 20, 17, 47, 41, 123000000, time.Local)},
			want: []byte(`1724147261123`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.time.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
