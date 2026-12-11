package auth

import (
	"reflect"
	"testing"
)

func TestAccess_GetAccessMenus(t *testing.T) {

	type args struct {
		accessValue Access
	}
	tests := []struct {
		name string
		a    *Access
		args args
		want map[Access]string
	}{
		// TODO: Add test cases.
		{
			name: "Test Case 1",
			args: args{
				accessValue: ACCESS_AKUNTANSI,
			},
			want: map[Access]string{
				ACCESS_AKUNTANSI: ACCESS_MENU_AKUNTANSI,
			},
		},
		{
			name: "Test Case 2",
			args: args{
				accessValue: ACCESS_KEUANGAN,
			},
			want: map[Access]string{
				ACCESS_KEUANGAN: ACCESS_MENU_KEUANGAN,
			},
		},
		{
			name: "Test Case 3",
			args: args{
				accessValue: ACCESS_PENJUALAN,
			},
			want: map[Access]string{
				ACCESS_PENJUALAN: ACCESS_MENU_PENJUALAN,
			},
		},
		{
			name: "Test Case 4",
			args: args{
				accessValue: ACCESS_PEMBELIAN,
			},
			want: map[Access]string{
				ACCESS_PEMBELIAN: ACCESS_MENU_PEMBELIAN,
			},
		},
		{
			name: "Test Case 5",
			args: args{
				accessValue: ACCESS_INSIGHT,
			},
			want: map[Access]string{
				ACCESS_INSIGHT: ACCESS_MENU_INSIGHT,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.GetAccessMenus(tt.args.accessValue); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Access.GetAccessMenus() = %v, want %v", got, tt.want)
			}
		})
	}
}
