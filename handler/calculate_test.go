package handler

import (
	"database/sql"
	"maps"
	"testing"
)

func Test_sumPopulationByCountryCode(t *testing.T) {
	// ここにテストケースを書いていく
	cases := []struct {
		name   string           // テストケースの名前
		cities []City           // テストケースの入力
		want   map[string]int64 // 期待される結果
	}{
		{
			name:   "empty input",
			cities: []City{},
			want:   map[string]int64{},
		},
		{
			name: "single country",
			cities: []City{
			{
				CountryCode: sql.NullString{
					String: "JPN",
					Valid:  true,
				},
				Population: sql.NullInt64{
					Int64: 100,
					Valid: true,
				},
			},
		},
		want: map[string]int64{"JPN": 100},
	},
	}
	for _, tt := range cases {
		// サブテストの実行
		t.Run(tt.name, func(t *testing.T) {
			got := sumPopulationByCountryCode(tt.cities)
			if !maps.Equal(got, tt.want) {
				t.Errorf("sumPopulationByCountryCode(%v) = %v, want %v", tt.cities, got, tt.want)
			}
		})
	}
}