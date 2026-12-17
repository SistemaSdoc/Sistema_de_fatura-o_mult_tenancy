package main

import (
	"reflect"
	"testing"
	"time"
)

func TestRetryDelay(t *testing.T) {
	tests := []struct {
		failures int
		expected time.Duration
	}{
		{0, 2 * time.Second},
		{1, 2 * time.Second},
		{2, 4 * time.Second},
		{3, 8 * time.Second},
		{4, 16 * time.Second},
		{5, 30 * time.Second},
		{6, 30 * time.Second},
		{10, 30 * time.Second},
	}

	for _, tt := range tests {
		if got := retryDelay(tt.failures); got != tt.expected {
			t.Errorf(
				"retryDelay(%d) = %s; esperado %s",
				tt.failures,
				got,
				tt.expected,
			)
		}
	}
}

func TestCapabilitiesForPlatform(t *testing.T) {
	tests := []struct {
		platform string
		expected []string
	}{
		{
			platform: "linux",
			expected: []string{"cups", "usb", "network", "escpos"},
		},
		{
			platform: "darwin",
			expected: []string{"cups", "network", "escpos"},
		},
		{
			platform: "windows",
			expected: []string{"windows_spooler", "network", "escpos"},
		},
		{
			platform: "freebsd",
			expected: []string{"network", "escpos"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.platform, func(t *testing.T) {
			got := capabilitiesForPlatform(tt.platform)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"capabilitiesForPlatform(%q) = %v; esperado %v",
					tt.platform,
					got,
					tt.expected,
				)
			}
		})
	}
}
