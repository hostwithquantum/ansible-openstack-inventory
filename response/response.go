package response

import (
	log "log/slog"
)

func BuildEmptyRepository(err error) string {
	// print empty inventory
	if err != nil {
		// goes to stderr, stdout must stay valid JSON for Ansible
		log.Error(err.Error())
	}

	return "{\"_meta\": {\"hostvars\": {}}}"
}
