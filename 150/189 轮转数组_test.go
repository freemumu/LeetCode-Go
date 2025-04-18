package _50

import (
	"fmt"
	"testing"
)

func Test_rotate(t *testing.T) {
	type args struct {
		nums []int
		k    int
	}
	tests := []struct {
		name string
		args args
	}{
		{name: "test1", args: args{nums: []int{10, 11, 12, 13, 14}, k: 2}},
		{name: "test2", args: args{nums: []int{10, 11, 12, 13, 14}, k: 4}},
		{name: "test3", args: args{nums: []int{10, 11, 12, 13}, k: 2}},
		{name: "test4", args: args{nums: []int{10, 11, 12, 13, 14, 15}, k: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rotate(tt.args.nums, tt.args.k)
			fmt.Printf("%#v\n", tt.args.nums)
		})
	}
}
