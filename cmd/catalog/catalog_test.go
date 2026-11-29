package main

import "testing"

func TestFormatPrice(t *testing.T) {
	for _, tc := range []struct {
		grosz int64
		want  string
	}{
		{69000000, "690 000 zł"},
		{123456789, "1 234 567,89 zł"},
		{105, "1,05 zł"},
	} {
		if got := formatPrice(tc.grosz); got != tc.want {
			t.Errorf("formatPrice(%d) = %q, want %q", tc.grosz, got, tc.want)
		}
	}
}

func TestFormatArea(t *testing.T) {
	for _, tc := range []struct {
		cm2  int64
		want string
	}{
		{500000, "50 m²"},
		{504000, "50,40 m²"},
		{500100, "50,01 m²"},
	} {
		if got := formatArea(tc.cm2); got != tc.want {
			t.Errorf("formatArea(%d) = %q, want %q", tc.cm2, got, tc.want)
		}
	}
}
