# Bash completion script for githelper
# To install, source this file or add to your .bashrc:
#   source /path/to/completions/githelper.bash

_githelper() {
    local cur prev words cword
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    words=("${COMP_WORDS[@]}")

    # Commands
    local commands="bisect blame branch cherry-pick clean clone commit copy gist issue log notification org pr prune prune-remotes rebase-interactive rebase-squash recover refresh release rescue resolve restore squash stash switch sync sync-fork tag undo version workflow worktree"

    # Subcommands for each command
    local branch_subcommands="cleanup compare create protect rename sync"
    local gist_subcommands="clone create delete list view"
    local issue_subcommands="assign close comment create edit label list reopen view"
    local notification_subcommands="list mark-read subscribe unsubscribe"
    local org_subcommands="members permissions repos teams"
    local pr_subcommands="close comment create list merge view"
    local release_subcommands="create delete draft edit list publish view"
    local repo_subcommands="branches collaborators info settings topics update webhooks"
    local stash_subcommands="apply create drop list pop show"
    local tag_subcommands="create delete list push release"
    local workflow_subcommands="approve cancel list logs run status view"

    # Flags
    local global_flags="--config --debug --help"

    # Handle global flags
    if [[ "$cur" == -* ]]; then
        COMPREPLY=($(compgen -W "$global_flags" -- "$cur"))
        return 0
    fi

    # Handle command completion
    if [[ $COMP_CWORD -eq 1 ]]; then
        COMPREPLY=($(compgen -W "$commands" -- "$cur"))
        return 0
    fi

    local cmd="${words[1]}"
    local subcmd="${words[2]}"

    # Branch command
    if [[ "$cmd" == "branch" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$branch_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "cleanup" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--remote" -- "$cur"))
        elif [[ "$subcmd" == "rename" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--force --remote" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--switch -s" -- "$cur"))
        elif [[ "$subcmd" == "compare" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "compare" ]] && [[ $COMP_CWORD -eq 4 ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "protect" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "rename" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "rename" ]] && [[ $COMP_CWORD -eq 4 ]]; then
            # Second argument for rename
            :
        fi
    # Gist command
    elif [[ "$cmd" == "gist" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$gist_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--description -d --file -f --public -p" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$prev" != -* ]] && [[ $COMP_CWORD -eq 3 ]]; then
            _filedir
        elif [[ "$subcmd" == "view" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            # Could complete gist IDs, but requires API call - skip for now
            :
        elif [[ "$subcmd" == "delete" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            # Could complete gist IDs, but requires API call - skip for now
            :
        elif [[ "$subcmd" == "clone" ]] && [[ $COMP_CWORD -eq 3 ]]; then
            # Could complete gist IDs, but requires API call - skip for now
            :
        fi
    # Issue command
    elif [[ "$cmd" == "issue" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$issue_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--assign --body -b --labels --title -t" -- "$cur"))
        elif [[ "$subcmd" == "list" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--state -s" -- "$cur"))
        elif [[ "$subcmd" == "list" ]] && [[ "$prev" == "--state" ]] || [[ "$prev" == "-s" ]]; then
            COMPREPLY=($(compgen -W "open closed all" -- "$cur"))
        elif [[ "$subcmd" == "comment" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--message -m" -- "$cur"))
        elif [[ "$subcmd" == "view" ]] || [[ "$subcmd" == "close" ]] || [[ "$subcmd" == "reopen" ]] || [[ "$subcmd" == "edit" ]] || [[ "$subcmd" == "comment" ]] || [[ "$subcmd" == "assign" ]] || [[ "$subcmd" == "label" ]]; then
            if [[ $COMP_CWORD -eq 3 ]]; then
                # Could complete issue numbers, but requires API call - skip for now
                :
            fi
        fi
    # Notification command
    elif [[ "$cmd" == "notification" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$notification_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "list" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--all --participating" -- "$cur"))
        fi
    # Org command
    elif [[ "$cmd" == "org" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$org_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "repos" ]] || [[ "$subcmd" == "members" ]] || [[ "$subcmd" == "teams" ]] || [[ "$subcmd" == "permissions" ]]; then
            if [[ "$cur" == -* ]]; then
                COMPREPLY=($(compgen -W "--org -o" -- "$cur"))
            fi
        fi
    # PR command
    elif [[ "$cmd" == "pr" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$pr_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--base --body -b --draft --labels --reviewers --title -t" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$prev" == "--base" ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "list" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--state -s" -- "$cur"))
        elif [[ "$subcmd" == "list" ]] && [[ "$prev" == "--state" ]] || [[ "$prev" == "-s" ]]; then
            COMPREPLY=($(compgen -W "open closed all" -- "$cur"))
        elif [[ "$subcmd" == "merge" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--method -m" -- "$cur"))
        elif [[ "$subcmd" == "merge" ]] && [[ "$prev" == "--method" ]] || [[ "$prev" == "-m" ]]; then
            COMPREPLY=($(compgen -W "merge squash rebase" -- "$cur"))
        elif [[ "$subcmd" == "view" ]] || [[ "$subcmd" == "merge" ]] || [[ "$subcmd" == "close" ]] || [[ "$subcmd" == "comment" ]]; then
            if [[ $COMP_CWORD -eq 3 ]]; then
                # Could complete PR numbers, but requires API call - skip for now
                :
            fi
        fi
    # Release command
    elif [[ "$cmd" == "release" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$release_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--body -b --draft --name -n --prerelease --target" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$prev" == "--target" ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "edit" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--body -b --draft --name -n --prerelease" -- "$cur"))
        elif [[ "$subcmd" == "view" ]] || [[ "$subcmd" == "edit" ]] || [[ "$subcmd" == "delete" ]] || [[ "$subcmd" == "publish" ]] || [[ "$subcmd" == "draft" ]]; then
            if [[ $COMP_CWORD -eq 3 ]]; then
                # Could complete release tags, but requires API call - skip for now
                :
            fi
        fi
    # Repo command
    elif [[ "$cmd" == "repo" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$repo_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "update" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--archived --default-branch --description --has-issues --has-projects --has-wiki --homepage --private --public" -- "$cur"))
        elif [[ "$subcmd" == "topics" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--set" -- "$cur"))
        elif [[ "$subcmd" == "branches" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--protected" -- "$cur"))
        fi
    # Stash command
    elif [[ "$cmd" == "stash" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$stash_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--include-untracked --message -m" -- "$cur"))
        elif [[ "$subcmd" == "show" ]] || [[ "$subcmd" == "apply" ]] || [[ "$subcmd" == "drop" ]] || [[ "$subcmd" == "pop" ]]; then
            if [[ $COMP_CWORD -eq 3 ]]; then
                _githelper_complete_stash_indexes
            fi
        fi
    # Tag command
    elif [[ "$cmd" == "tag" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$tag_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "create" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--annotate --force --message -m" -- "$cur"))
        elif [[ "$subcmd" == "delete" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--remote" -- "$cur"))
        elif [[ "$subcmd" == "push" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--force" -- "$cur"))
        elif [[ "$subcmd" == "release" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--body --draft --name --prerelease --target" -- "$cur"))
        elif [[ "$subcmd" == "release" ]] && [[ "$prev" == "--target" ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "delete" ]] || [[ "$subcmd" == "push" ]] || [[ "$subcmd" == "release" ]]; then
            if [[ $COMP_CWORD -eq 3 ]]; then
                _githelper_complete_tags
            fi
        fi
    # Workflow command
    elif [[ "$cmd" == "workflow" ]]; then
        if [[ $COMP_CWORD -eq 2 ]]; then
            COMPREPLY=($(compgen -W "$workflow_subcommands" -- "$cur"))
        elif [[ "$subcmd" == "run" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--branch -b --input --ref" -- "$cur"))
        elif [[ "$subcmd" == "run" ]] && [[ "$prev" == "--branch" ]] || [[ "$prev" == "-b" ]] || [[ "$prev" == "--ref" ]]; then
            _githelper_complete_branches
        elif [[ "$subcmd" == "approve" ]] && [[ "$cur" == -* ]]; then
            COMPREPLY=($(compgen -W "--env -e" -- "$cur"))
        fi
    # Commit command
    elif [[ "$cmd" == "commit" ]] && [[ "$cur" == -* ]]; then
        COMPREPLY=($(compgen -W "--ai -a --no-edit -n --type -t" -- "$cur"))
    # Switch command
    elif [[ "$cmd" == "switch" ]] && [[ "$cur" == -* ]]; then
        COMPREPLY=($(compgen -W "--all --sort" -- "$cur"))
    elif [[ "$cmd" == "switch" ]] && [[ "$prev" == "--sort" ]]; then
        COMPREPLY=($(compgen -W "date name" -- "$cur"))
    # Log command
    elif [[ "$cmd" == "log" ]] && [[ "$cur" == -* ]]; then
        COMPREPLY=($(compgen -W "--all --author --grep --graph --limit --no-fzf --since --stats --until" -- "$cur"))
    fi

    return 0
}

# Helper function to complete branch names
_githelper_complete_branches() {
    local branches
    if command -v git >/dev/null 2>&1; then
        branches=$(git branch --format='%(refname:short)' 2>/dev/null)
        branches="$branches $(git branch -r --format='%(refname:short)' 2>/dev/null | sed 's|origin/||')"
        COMPREPLY=($(compgen -W "$branches" -- "$cur"))
    fi
}

# Helper function to complete tag names
_githelper_complete_tags() {
    local tags
    if command -v git >/dev/null 2>&1; then
        tags=$(git tag -l 2>/dev/null)
        COMPREPLY=($(compgen -W "$tags" -- "$cur"))
    fi
}

# Helper function to complete stash indexes
_githelper_complete_stash_indexes() {
    local indexes
    if command -v git >/dev/null 2>&1; then
        local stash_count=$(git stash list 2>/dev/null | wc -l)
        if [[ $stash_count -gt 0 ]]; then
            indexes=$(seq 0 $((stash_count - 1)))
            COMPREPLY=($(compgen -W "$indexes" -- "$cur"))
        fi
    fi
}

complete -F _githelper githelper

