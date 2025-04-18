package _50

import "testing"

func Test_candy(t *testing.T) {
	type args struct {
		ratings []int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "test1",
			args: args{ratings: []int{1, 2, 3, 2, 1}},
			want: 9,
		},
		{
			name: "test2",
			args: args{ratings: []int{1, 0, 2}},
			want: 5,
		}, {
			name: "test3",
			args: args{ratings: []int{1, 2, 2}},
			want: 4,
		}, {
			name: "test4",
			args: args{ratings: []int{5, 4, 3, 2, 1}},
			want: 15,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := candy(tt.args.ratings); got != tt.want {
				t.Errorf("candy() = %v, want %v", got, tt.want)
			}
		})
	}
}
