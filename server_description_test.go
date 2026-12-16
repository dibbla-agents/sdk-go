package sdk

import (
	"testing"
)

// DIB-3292: the server's own description, from the option or the
// environment, the option first.
func TestServerDescriptionOptionAndEnvironment(t *testing.T) {
	t.Setenv("SERVER_DESCRIPTION", "From the environment.")
	if got := defaultConfig().ServerDescription; got != "From the environment." {
		t.Errorf("from SERVER_DESCRIPTION = %q", got)
	}
	c := defaultConfig()
	WithServerDescription("From the option.")(c)
	if c.ServerDescription != "From the option." {
		t.Errorf("WithServerDescription = %q", c.ServerDescription)
	}
	t.Setenv("SERVER_DESCRIPTION", "")
	if got := defaultConfig().ServerDescription; got != "" {
		t.Errorf("unset = %q, want none", got)
	}
}
