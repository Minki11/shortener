package utils

import (
	"testing"
)

func TestNormalizeSource_Empty(t *testing.T) {
	referer := ""
	if NormalizeSource(referer) != "direct" {
		t.Error("Error normalize empry")
	}
}

func TestNormalizeSource_google(t *testing.T) {
	referer := "https://www.google.com/search?gs_ssp=eJzj4tTP1TcwMU02T1JgNGB0YPBiS8_PT89JBQBASQXT&q=google&oq=goog&gs_lcrp=EgZjaHJvbWUqEwgBEC4YgwEYxwEYsQMY0QMYgAQyBggAEEUYOTITCAEQLhiDARjHARixAxjRAxiABDITCAIQLhiDARjHARixAxjRAxiABDIKCAMQABixAxiABDINCAQQABiDARixAxiABDIGCAUQRRg8MgYIBhBFGEEyBggHEEUYQdIBCDI1NzlqMGo3qAIIsAIB&sourceid=chrome&ie=UTF-8"
	if NormalizeSource(referer) != "google.com" {
		t.Error("Error normalize google")
	}
}

func TestNormalizeSource_Trash(t *testing.T) {
	referer := "aewgfsedrhsthsdthgsdfgvdsfgsergserfgsdfgdfg"
	if NormalizeSource(referer) != "direct" {
		t.Error("Error normalize trash")
	}
}

func TestNormalizeSource_NoScheme(t *testing.T) {
	referer := "www.google.com/sdrgfsdfgdsfgdfg"
	if NormalizeSource(referer) != "direct" {
		t.Error("Error normalize NoScheme")
	}
}
