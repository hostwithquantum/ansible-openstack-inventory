package response_test

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"

	"github.com/hostwithquantum/ansible-openstack-inventory/response"
	"github.com/stretchr/testify/assert"
)

var (
	expectation = "{\"_meta\": {\"hostvars\": {}}}"
)

func TestError_BuildEmptyResponse(t *testing.T) {
	empty := response.BuildEmptyRepository(errors.New("foo"))

	// cannot return error in response -> Ansible barfs
	assert.Equal(t, expectation, empty, "Broken empty thing:\n %v\n (expected: %v)", empty, expectation)
}

func TestNoError_BuildEmptyResponse(t *testing.T) {
	empty := response.BuildEmptyRepository(nil)
	assert.Equal(t, expectation, empty, "Broken empty thing:\n %v\n (expected: %v)", empty, expectation)
}

func TestError_IsLogged(t *testing.T) {
	var buf bytes.Buffer

	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	response.BuildEmptyRepository(errors.New("foo"))

	// visible without --debug
	assert.Contains(t, buf.String(), "level=ERROR")
	assert.Contains(t, buf.String(), "msg=foo")
}
