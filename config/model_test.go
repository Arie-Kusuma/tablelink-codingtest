package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Set some environment variables for testing
	os.Setenv("ENV", "test")
	os.Setenv("HTTP_PORT", "9000")
	os.Setenv("HTTP_WRITE_TIMEOUT", "40")
	os.Setenv("DATABASE_HOST", "testhost")
	os.Setenv("DATABASE_PORT", "5432")
	os.Setenv("DATABASE_NAME", "testdb")
	os.Setenv("DATABASE_USER", "testuser")
	os.Setenv("DATABASE_PASSWORD", "testpass")
	os.Setenv("DATABASE_SSL_MODE", "require")
	os.Setenv("JWT_SECRET", "testsecret")
	os.Setenv("APP_VERSION", "v1.0.0")
	defer func() {
		// Clean up environment variables after test
		os.Unsetenv("ENV")
		os.Unsetenv("HTTP_PORT")
		os.Unsetenv("HTTP_WRITE_TIMEOUT")
		os.Unsetenv("DATABASE_HOST")
		os.Unsetenv("DATABASE_PORT")
		os.Unsetenv("DATABASE_NAME")
		os.Unsetenv("DATABASE_USER")
		os.Unsetenv("DATABASE_PASSWORD")
		os.Unsetenv("DATABASE_SSL_MODE")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("APP_VERSION")
	}()

	// Create a new config instance
	c := &Config{}

	// Load the config
	c.LoadConfig("../config")

	// Verify that environment variables override the default values
	if c.Env != "test" {
		t.Errorf("Expected Env to be 'test', got '%s'", c.Env)
	}

	if c.Http.Port != 9000 {
		t.Errorf("Expected Http.Port to be 9000, got %d", c.Http.Port)
	}

	if c.Http.WriteTimeout != 40 {
		t.Errorf("Expected Http.WriteTimeout to be 40, got %d", c.Http.WriteTimeout)
	}

	if c.Database.Host != "testhost" {
		t.Errorf("Expected Database.Host to be 'testhost', got '%s'", c.Database.Host)
	}

	if c.Database.Port != "5432" {
		t.Errorf("Expected Database.Port to be '5432', got '%s'", c.Database.Port)
	}

	if c.Database.Name != "testdb" {
		t.Errorf("Expected Database.Name to be 'testdb', got '%s'", c.Database.Name)
	}

	if c.Database.User != "testuser" {
		t.Errorf("Expected Database.User to be 'testuser', got '%s'", c.Database.User)
	}

	if c.Database.Password != "testpass" {
		t.Errorf("Expected Database.Password to be 'testpass', got '%s'", c.Database.Password)
	}

	if c.Database.SSLMode != "require" {
		t.Errorf("Expected Database.SSLMode to be 'require', got '%s'", c.Database.SSLMode)
	}

	if c.JWT.Secret != "testsecret" {
		t.Errorf("Expected JWT.Secret to be 'testsecret', got '%s'", c.JWT.Secret)
	}

	if c.AppVer != "v1.0.0" {
		t.Errorf("Expected AppVer to be 'v1.0.0', got '%s'", c.AppVer)
	}

}
