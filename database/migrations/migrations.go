package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_25_100000_create_workspaces_table", Run: createWorkspacesTable},
	{Name: "2026_12_25_100100_create_workspace_members_table", Run: createWorkspaceMembersTable},
	{Name: "2026_12_25_100200_create_workspace_invitations_table", Run: createWorkspaceInvitationsTable},
	{Name: "2026_12_26_100000_create_plans_table", Run: createPlansTable},
	{Name: "2026_12_26_100100_create_rates_table", Run: createRatesTable},
	{Name: "2026_12_26_100200_create_proposals_table", Run: createProposalsTable},
	{Name: "2026_12_26_100300_create_proposal_events_table", Run: createProposalEventsTable},
	{Name: "2026_12_27_100000_create_presets_table", Run: createPresetsTable},
	{Name: "2026_12_27_100100_add_preset_to_rates_table", Run: addPresetToRatesTable},
}
