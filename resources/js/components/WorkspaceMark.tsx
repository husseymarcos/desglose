import type { Workspace } from '../types';

/** The workspace's logo, or its initial on its own color. */
export default function WorkspaceMark({ workspace }: { workspace: Workspace }) {
    if (workspace.logo_url) {
        return (
            <img src={workspace.logo_url} alt="" className="h-9 w-auto max-w-28 shrink-0 rounded-md object-contain" />
        );
    }
    return (
        <span
            aria-hidden="true"
            className="grid size-9 shrink-0 place-items-center rounded-lg font-semibold"
            style={{ backgroundColor: workspace.color, color: workspace.text_color }}
        >
            {Array.from(workspace.name)[0]?.toUpperCase()}
        </span>
    );
}
