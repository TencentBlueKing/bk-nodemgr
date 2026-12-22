#!/bin/sh
set -eu

export BKAI_APP_CODE="${BK_APP_CODE:?BK_APP_CODE is required}"
export BKAI_APP_SECRET="${BK_APP_SECRET:?BK_APP_SECRET is required}"
unset BK_NODEMGR_KMS_PRIVATE_KEY_GLOBAL BK_APP_CODE BK_APP_SECRET

# bkai-init 0.1.7 rejects global outside system-bkaidev before reaching the platform.
if [ "$BKPAAS_MULTI_TENANT_MODE" = "true" ]; then
	set -- --tenant-id "${BKAI_TENANT_ID:?BKAI_TENANT_ID is required}" "$@"
else
	set -- --var BKAI_GENERATE_TYPE=public "$@"
fi

exec bkai-init sync --confirm -f /app/package/bkai.yaml --space "${BKAI_SPACE_ID:?BKAI_SPACE_ID is required}" "$@"
