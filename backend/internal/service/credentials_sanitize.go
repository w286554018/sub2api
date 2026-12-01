package service

import "github.com/Wei-Shaw/sub2api/internal/domain"

// SanitizeStoredCredentials strips secrets that must never be persisted on the
// account credentials map after conversion to OAuth tokens (Grok Web SSO / password).
// Call from admin create/update/import/apply-oauth paths.
//
// Leonardo's native account refresh needs the stored cookie. For other
// platforms remove the session cookie left over after OAuth conversion.
//
// Bulk paths pass an empty platform label. Stripping cookie there is intentional and harmless: bulk credentials are a JSONB merge delta, so dropping the
// key means "leave the stored cookie alone" rather than clearing it.
func SanitizeStoredCredentials(platform string, creds map[string]any) map[string]any {
	if creds == nil {
		return nil
	}
	for _, key := range []string{
		"password", "sso_token", "sso", "sso-rw", "clearTextPassword",
	} {
		delete(creds, key)
	}
	if platform != domain.PlatformLeonardo {
		delete(creds, "cookie")
	}
	return creds
}
