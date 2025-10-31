# Fish completion script for githelper
# To install, copy this file to ~/.config/fish/completions/githelper.fish
# Or place it in the completions directory and link it

complete -c githelper -n "__fish_use_subcommand" -s h -l help -d "Show help"
complete -c githelper -n "__fish_use_subcommand" -l debug -d "Enable debug logging"
complete -c githelper -n "__fish_use_subcommand" -l config -d "Config file path" -r

# Top-level commands
complete -c githelper -n "__fish_use_subcommand" -f -a "bisect" -d "Run git bisect"
complete -c githelper -n "__fish_use_subcommand" -f -a "blame" -d "Show git blame"
complete -c githelper -n "__fish_use_subcommand" -f -a "branch" -d "Manage git branches"
complete -c githelper -n "__fish_use_subcommand" -f -a "cherry-pick" -d "Cherry-pick commits"
complete -c githelper -n "__fish_use_subcommand" -f -a "clean" -d "Clean untracked files"
complete -c githelper -n "__fish_use_subcommand" -f -a "clone" -d "Clone repositories"
complete -c githelper -n "__fish_use_subcommand" -f -a "commit" -d "Generate and make a conventional commit"
complete -c githelper -n "__fish_use_subcommand" -f -a "copy" -d "Copy repositories"
complete -c githelper -n "__fish_use_subcommand" -f -a "gist" -d "Manage GitHub gists"
complete -c githelper -n "__fish_use_subcommand" -f -a "issue" -d "Manage GitHub issues"
complete -c githelper -n "__fish_use_subcommand" -f -a "log" -d "View git log"
complete -c githelper -n "__fish_use_subcommand" -f -a "notification" -d "Manage GitHub notifications"
complete -c githelper -n "__fish_use_subcommand" -f -a "org" -d "Manage GitHub organizations"
complete -c githelper -n "__fish_use_subcommand" -f -a "pr" -d "Manage GitHub pull requests"
complete -c githelper -n "__fish_use_subcommand" -f -a "prune" -d "Prune branches"
complete -c githelper -n "__fish_use_subcommand" -f -a "prune-remotes" -d "Prune remote branches"
complete -c githelper -n "__fish_use_subcommand" -f -a "rebase-interactive" -d "Interactive rebase"
complete -c githelper -n "__fish_use_subcommand" -f -a "rebase-squash" -d "Rebase and squash"
complete -c githelper -n "__fish_use_subcommand" -f -a "recover" -d "Recover lost commits"
complete -c githelper -n "__fish_use_subcommand" -f -a "refresh" -d "Refresh repository"
complete -c githelper -n "__fish_use_subcommand" -f -a "release" -d "Manage GitHub releases"
complete -c githelper -n "__fish_use_subcommand" -f -a "rescue" -d "Rescue lost work"
complete -c githelper -n "__fish_use_subcommand" -f -a "resolve" -d "Resolve conflicts"
complete -c githelper -n "__fish_use_subcommand" -f -a "restore" -d "Restore files"
complete -c githelper -n "__fish_use_subcommand" -f -a "squash" -d "Squash commits"
complete -c githelper -n "__fish_use_subcommand" -f -a "stash" -d "Manage git stashes"
complete -c githelper -n "__fish_use_subcommand" -f -a "switch" -d "Interactively switch between Git branches"
complete -c githelper -n "__fish_use_subcommand" -f -a "sync" -d "Sync with remote"
complete -c githelper -n "__fish_use_subcommand" -f -a "sync-fork" -d "Sync fork with upstream"
complete -c githelper -n "__fish_use_subcommand" -f -a "tag" -d "Manage git tags"
complete -c githelper -n "__fish_use_subcommand" -f -a "undo" -d "Undo git operations"
complete -c githelper -n "__fish_use_subcommand" -f -a "version" -d "Show version"
complete -c githelper -n "__fish_use_subcommand" -f -a "workflow" -d "Manage GitHub workflows"
complete -c githelper -n "__fish_use_subcommand" -f -a "worktree" -d "Manage git worktrees"

# Branch subcommands
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "cleanup" -d "Delete merged branches"
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "compare" -d "Compare two branches"
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "create" -d "Create a new branch"
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "protect" -d "Protect a branch via GitHub API"
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "rename" -d "Rename a branch"
complete -c githelper -n "__fish_seen_subcommand_from branch" -f -a "sync" -d "Sync current branch with remote"

complete -c githelper -n "__fish_seen_subcommand_from branch cleanup" -l remote -d "Also delete remote branches"
complete -c githelper -n "__fish_seen_subcommand_from branch compare" -f -k -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from branch create" -s s -l switch -d "Switch to new branch"
complete -c githelper -n "__fish_seen_subcommand_from branch protect" -f -k -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from branch rename" -l force -d "Force rename"
complete -c githelper -n "__fish_seen_subcommand_from branch rename" -l remote -d "Also update remote"
complete -c githelper -n "__fish_seen_subcommand_from branch rename" -f -k -a "(__fish_git_branches)"

# Gist subcommands
complete -c githelper -n "__fish_seen_subcommand_from gist" -f -a "clone" -d "Clone a gist"
complete -c githelper -n "__fish_seen_subcommand_from gist" -f -a "create" -d "Create a new gist"
complete -c githelper -n "__fish_seen_subcommand_from gist" -f -a "delete" -d "Delete a gist"
complete -c githelper -n "__fish_seen_subcommand_from gist" -f -a "list" -d "List your gists"
complete -c githelper -n "__fish_seen_subcommand_from gist" -f -a "view" -d "View a gist"

complete -c githelper -n "__fish_seen_subcommand_from gist create" -s p -l public -d "Make gist public"
complete -c githelper -n "__fish_seen_subcommand_from gist create" -s d -l description -d "Gist description" -r
complete -c githelper -n "__fish_seen_subcommand_from gist create" -s f -l file -d "Additional file" -r -F
complete -c githelper -n "__fish_seen_subcommand_from gist create" -f -F

# Issue subcommands
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "assign" -d "Assign an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "close" -d "Close an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "comment" -d "Comment on an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "create" -d "Create a new issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "edit" -d "Edit an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "label" -d "Label an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "list" -d "List issues"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "reopen" -d "Reopen an issue"
complete -c githelper -n "__fish_seen_subcommand_from issue" -f -a "view" -d "View an issue"

complete -c githelper -n "__fish_seen_subcommand_from issue create" -s t -l title -d "Issue title" -r
complete -c githelper -n "__fish_seen_subcommand_from issue create" -s b -l body -d "Issue description" -r
complete -c githelper -n "__fish_seen_subcommand_from issue create" -l labels -d "Comma-separated labels" -r
complete -c githelper -n "__fish_seen_subcommand_from issue create" -l assign -d "Assignee username" -r
complete -c githelper -n "__fish_seen_subcommand_from issue list" -s s -l state -d "Filter by state" -x -a "open closed all"
complete -c githelper -n "__fish_seen_subcommand_from issue comment" -s m -l message -d "Comment message" -r

# Notification subcommands
complete -c githelper -n "__fish_seen_subcommand_from notification" -f -a "list" -d "List notifications"
complete -c githelper -n "__fish_seen_subcommand_from notification" -f -a "mark-read" -d "Mark notifications as read"
complete -c githelper -n "__fish_seen_subcommand_from notification" -f -a "subscribe" -d "Subscribe to notifications"
complete -c githelper -n "__fish_seen_subcommand_from notification" -f -a "unsubscribe" -d "Unsubscribe from notifications"

complete -c githelper -n "__fish_seen_subcommand_from notification list" -l all -d "Show all notifications"
complete -c githelper -n "__fish_seen_subcommand_from notification list" -l participating -d "Show only participating"

# Org subcommands
complete -c githelper -n "__fish_seen_subcommand_from org" -f -a "members" -d "List organization members"
complete -c githelper -n "__fish_seen_subcommand_from org" -f -a "permissions" -d "Check permissions"
complete -c githelper -n "__fish_seen_subcommand_from org" -f -a "repos" -d "List organization repositories"
complete -c githelper -n "__fish_seen_subcommand_from org" -f -a "teams" -d "List organization teams"

complete -c githelper -n "__fish_seen_subcommand_from org" -s o -l org -d "Organization name" -r

# PR subcommands
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "close" -d "Close a pull request"
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "comment" -d "Comment on a pull request"
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "create" -d "Create a new pull request"
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "list" -d "List pull requests"
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "merge" -d "Merge a pull request"
complete -c githelper -n "__fish_seen_subcommand_from pr" -f -a "view" -d "View a pull request"

complete -c githelper -n "__fish_seen_subcommand_from pr create" -s t -l title -d "PR title" -r
complete -c githelper -n "__fish_seen_subcommand_from pr create" -s b -l body -d "PR description" -r
complete -c githelper -n "__fish_seen_subcommand_from pr create" -l base -d "Base branch" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from pr create" -l draft -d "Create as draft"
complete -c githelper -n "__fish_seen_subcommand_from pr create" -l labels -d "Comma-separated labels" -r
complete -c githelper -n "__fish_seen_subcommand_from pr create" -l reviewers -d "Comma-separated reviewers" -r
complete -c githelper -n "__fish_seen_subcommand_from pr list" -s s -l state -d "Filter by state" -x -a "open closed all"
complete -c githelper -n "__fish_seen_subcommand_from pr merge" -s m -l method -d "Merge method" -x -a "merge squash rebase"

# Release subcommands
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "create" -d "Create a release"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "delete" -d "Delete a release"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "draft" -d "Create a draft release"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "edit" -d "Edit a release"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "list" -d "List releases"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "publish" -d "Publish a release"
complete -c githelper -n "__fish_seen_subcommand_from release" -f -a "view" -d "View a release"

complete -c githelper -n "__fish_seen_subcommand_from release create" -s n -l name -d "Release name" -r
complete -c githelper -n "__fish_seen_subcommand_from release create" -s b -l body -d "Release description" -r
complete -c githelper -n "__fish_seen_subcommand_from release create" -l target -d "Target commitish" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from release create" -l draft -d "Create as draft"
complete -c githelper -n "__fish_seen_subcommand_from release create" -l prerelease -d "Mark as prerelease"
complete -c githelper -n "__fish_seen_subcommand_from release edit" -s n -l name -d "Release name" -r
complete -c githelper -n "__fish_seen_subcommand_from release edit" -s b -l body -d "Release description" -r
complete -c githelper -n "__fish_seen_subcommand_from release edit" -l draft -d "Mark as draft"
complete -c githelper -n "__fish_seen_subcommand_from release edit" -l prerelease -d "Mark as prerelease"

# Repo subcommands
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "branches" -d "List repository branches"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "collaborators" -d "List collaborators"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "info" -d "Show repository info"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "settings" -d "Show repository settings"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "topics" -d "Manage repository topics"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "update" -d "Update repository settings"
complete -c githelper -n "__fish_seen_subcommand_from repo" -f -a "webhooks" -d "List webhooks"

complete -c githelper -n "__fish_seen_subcommand_from repo update" -l description -d "Repository description" -r
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l private -d "Make repository private"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l public -d "Make repository public"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l homepage -d "Homepage URL" -r
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l has-issues -d "Enable issues"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l has-projects -d "Enable projects"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l has-wiki -d "Enable wiki"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l default-branch -d "Default branch" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from repo update" -l archived -d "Archive repository"
complete -c githelper -n "__fish_seen_subcommand_from repo topics" -l set -d "Set topics" -r
complete -c githelper -n "__fish_seen_subcommand_from repo branches" -l protected -d "Show only protected branches"

# Stash subcommands
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "apply" -d "Apply a stash without removing it"
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "create" -d "Create a new stash"
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "drop" -d "Remove a stash"
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "list" -d "List all stashes"
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "pop" -d "Apply and remove a stash"
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -a "show" -d "Show stash contents"

complete -c githelper -n "__fish_seen_subcommand_from stash create" -l include-untracked -d "Include untracked files"
complete -c githelper -n "__fish_seen_subcommand_from stash create" -s m -l message -d "Stash message" -r
complete -c githelper -n "__fish_seen_subcommand_from stash" -f -k -a "(__fish_git_stash_indexes)"

# Tag subcommands
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -a "create" -d "Create a new tag"
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -a "delete" -d "Delete a tag"
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -a "list" -d "List all tags"
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -a "push" -d "Push a tag to remote"
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -a "release" -d "Create a GitHub release from a tag"

complete -c githelper -n "__fish_seen_subcommand_from tag create" -s m -l message -d "Tag message" -r
complete -c githelper -n "__fish_seen_subcommand_from tag create" -l annotate -d "Create annotated tag"
complete -c githelper -n "__fish_seen_subcommand_from tag create" -l force -d "Force update"
complete -c githelper -n "__fish_seen_subcommand_from tag delete" -l remote -d "Also delete on remote"
complete -c githelper -n "__fish_seen_subcommand_from tag push" -l force -d "Force push"
complete -c githelper -n "__fish_seen_subcommand_from tag release" -l name -d "Release name" -r
complete -c githelper -n "__fish_seen_subcommand_from tag release" -l body -d "Release description" -r
complete -c githelper -n "__fish_seen_subcommand_from tag release" -l target -d "Target commitish" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from tag release" -l draft -d "Create as draft"
complete -c githelper -n "__fish_seen_subcommand_from tag release" -l prerelease -d "Mark as prerelease"
complete -c githelper -n "__fish_seen_subcommand_from tag" -f -k -a "(__fish_git_tags)"

# Workflow subcommands
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "approve" -d "Approve a workflow"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "cancel" -d "Cancel a workflow"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "list" -d "List workflows"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "logs" -d "View workflow logs"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "run" -d "Run a workflow"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "status" -d "Show workflow status"
complete -c githelper -n "__fish_seen_subcommand_from workflow" -f -a "view" -d "View workflow details"

complete -c githelper -n "__fish_seen_subcommand_from workflow run" -s b -l branch -d "Branch to run on" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from workflow run" -l ref -d "Ref to run on" -x -a "(__fish_git_branches)"
complete -c githelper -n "__fish_seen_subcommand_from workflow run" -l input -d "Workflow inputs" -r
complete -c githelper -n "__fish_seen_subcommand_from workflow approve" -s e -l env -d "Environment name" -r

# Commit flags
complete -c githelper -n "__fish_seen_subcommand_from commit" -s a -l ai -d "Use AI to generate commit message"
complete -c githelper -n "__fish_seen_subcommand_from commit" -s n -l no-edit -d "Skip editing"
complete -c githelper -n "__fish_seen_subcommand_from commit" -s t -l type -d "Commit type" -x -a "feat fix docs style refactor test chore"

# Switch flags
complete -c githelper -n "__fish_seen_subcommand_from switch" -l all -d "Show all branches"
complete -c githelper -n "__fish_seen_subcommand_from switch" -l sort -d "Sort by" -x -a "date name"

# Log flags
complete -c githelper -n "__fish_seen_subcommand_from log" -l all -d "Show all branches"
complete -c githelper -n "__fish_seen_subcommand_from log" -l author -d "Filter by author" -r
complete -c githelper -n "__fish_seen_subcommand_from log" -l grep -d "Search commit messages" -r
complete -c githelper -n "__fish_seen_subcommand_from log" -l graph -d "Show branch graph"
complete -c githelper -n "__fish_seen_subcommand_from log" -l limit -d "Limit commits" -r
complete -c githelper -n "__fish_seen_subcommand_from log" -l no-fzf -d "Disable fzf"
complete -c githelper -n "__fish_seen_subcommand_from log" -l since -d "Show commits after date" -r
complete -c githelper -n "__fish_seen_subcommand_from log" -l stats -d "Show statistics"
complete -c githelper -n "__fish_seen_subcommand_from log" -l until -d "Show commits before date" -r

# Helper functions for git completions
function __fish_git_branches
    if command -v git >/dev/null 2>&1
        git rev-parse --git-dir >/dev/null 2>&1; or return
        git branch --format='%(refname:short)' 2>/dev/null
        git branch -r --format='%(refname:short)' 2>/dev/null | sed 's|origin/||'
    end
end

function __fish_git_tags
    if command -v git >/dev/null 2>&1
        git rev-parse --git-dir >/dev/null 2>&1; or return
        git tag -l 2>/dev/null
    end
end

function __fish_git_stash_indexes
    if command -v git >/dev/null 2>&1
        git rev-parse --git-dir >/dev/null 2>&1; or return
        set -l stash_count (git stash list 2>/dev/null | wc -l | tr -d ' ')
        if test $stash_count -gt 0
            seq 0 (math $stash_count - 1)
        end
    end
end

