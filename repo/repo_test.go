package repo

import "testing"

func TestIsValidGitURL_HTTPS(t *testing.T) {
	if !isValidGitURL("https://github.com/example/repo.git") {
		t.Error("expected https URL to be valid")
	}
}

func TestIsValidGitURL_HTTP(t *testing.T) {
	if !isValidGitURL("http://github.com/example/repo.git") {
		t.Error("expected http URL to be valid")
	}
}

func TestIsValidGitURL_SSH(t *testing.T) {
	if !isValidGitURL("git@github.com:example/repo.git") {
		t.Error("expected git@ URL to be valid")
	}
}

func TestIsValidGitURL_SshScheme(t *testing.T) {
	if !isValidGitURL("ssh://git@github.com/example/repo.git") {
		t.Error("expected ssh:// URL to be valid")
	}
}

func TestIsValidGitURL_GitExtension(t *testing.T) {
	if !isValidGitURL("https://bitbucket.org/example/repo.git") {
		t.Error("expected .git extension to be valid")
	}
}

func TestIsValidGitURL_ValidWithoutGitExt(t *testing.T) {
	if !isValidGitURL("https://github.com/example/repo") {
		t.Error("expected https URL without .git to be valid (has protocol)")
	}
}

func TestIsValidGitURL_InvalidScheme(t *testing.T) {
	if isValidGitURL("ftp://github.com/example/repo") {
		t.Error("expected ftp URL without .git to be invalid")
	}
}

func TestIsValidGitURL_Empty(t *testing.T) {
	if isValidGitURL("") {
		t.Error("expected empty string to be invalid")
	}
}

func TestIsValidGitURL_NoHost(t *testing.T) {
	if isValidGitURL("https:///repo.git") {
		t.Error("expected URL without host to be invalid")
	}
}

func TestIsValidGitURL_SingleSegment(t *testing.T) {
	if isValidGitURL("repo.git") {
		t.Error("expected single segment to be invalid")
	}
}

func TestIsValidGitURL_LocalPath(t *testing.T) {
	if isValidGitURL("./local/path") {
		t.Error("expected local path to be invalid")
	}
}

func TestIsValidGitURL_GitLab(t *testing.T) {
	if !isValidGitURL("https://gitlab.com/example/repo.git") {
		t.Error("expected GitLab URL to be valid")
	}
}
