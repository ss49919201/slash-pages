package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name, addr, dsn string
		want            Config
		wantErr         bool
	}{
		{name: "default addr", dsn: "dsn", want: Config{Addr: defaultAddr, MySQLDSN: "dsn"}},
		{name: "custom addr", addr: ":80", dsn: "dsn", want: Config{Addr: ":80", MySQLDSN: "dsn"}},
		{name: "missing DSN", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDR", tt.addr)
			t.Setenv("MYSQL_DSN", tt.dsn)
			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
