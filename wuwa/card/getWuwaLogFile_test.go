package card_test

import (
	"testing"
	"wwtool/wuwa/card"
)

func TestGetLinkFromLog(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		file    string
		want    string
		wantErr bool
	}{
		// TODO: Add test cases.
		{
			name:    "Test case 1",
			file:    "D:/WeGameApps/rail_apps/Wuthering Waves(2002137)",
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := card.GetLinkFromLog(tt.file)
			t.Logf("GetLinkFromLog() = %v, want %v", got, tt.want)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetLinkFromLog() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetLinkFromLog() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetLinkFromLog() = %v, want %v", got, tt.want)
			}
		})
	}
}
