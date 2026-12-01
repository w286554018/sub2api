package handler

// Keep ordinary tool results and tool declarations on the zero-allocation path.
func mayContainCodexLegacyContext(body []byte) bool {
	return mayContainCodexCallOutputCandidate(body, "codex_apps_open_page", "codex_apps_selected_page_part_", "browser_info", "terminal_info", "goal_objective", "untrusted_context", "ide_context", "untrusted_content", "proposed_plan")
}
