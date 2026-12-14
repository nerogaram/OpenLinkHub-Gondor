package systray

import "testing"

type mockDPIProfile struct {
	Value uint16
}

type mockDeviceProfile struct {
	Profile  int
	Profiles map[int]mockDPIProfile
}

type mockMouse struct {
	DeviceProfile *mockDeviceProfile
}

func TestGetDpiFromInstance(t *testing.T) {
	tests := []struct {
		name     string
		instance any
		want     int
	}{
		{name: "nil interface", instance: nil, want: 0},
		{name: "typed nil pointer", instance: (*mockMouse)(nil), want: 0},
		{name: "nil device profile", instance: &mockMouse{}, want: 0},
		{
			name: "active DPI profile found",
			instance: &mockMouse{
				DeviceProfile: &mockDeviceProfile{
					Profile:  1,
					Profiles: map[int]mockDPIProfile{1: {Value: 780}},
				},
			},
			want: 780,
		},
		{
			name: "missing active profile index",
			instance: &mockMouse{
				DeviceProfile: &mockDeviceProfile{
					Profile:  5,
					Profiles: map[int]mockDPIProfile{1: {Value: 780}},
				},
			},
			want: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := getDpiFromInstance(tc.instance); got != tc.want {
				t.Fatalf("getDpiFromInstance() = %d, want %d", got, tc.want)
			}
		})
	}
}
