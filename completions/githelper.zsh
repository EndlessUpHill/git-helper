# Zsh completion script for githelper
# To install, add to your .zshrc:
#   fpath=(/path/to/completions $fpath)
#   autoload -U compinit && compinit

#compdef githelper

local -a commands subcommands

commands=(
    'bisect:Run git bisect'
    'blame:Show git blame'
    'branch:Manage git branches'
    'cherry-pick:Cherry-pick commits'
    'clean:Clean untracked files'
    'clone:Clone repositories'
    'commit:Generate and make a conventional commit'
    'copy:Copy repositories'
    'gist:Manage GitHub gists'
    'issue:Manage GitHub issues'
    'log:View git log'
    'notification:Manage GitHub notifications'
    'org:Manage GitHub organizations'
    'pr:Manage GitHub pull requests'
    'prune:Prune branches'
    'prune-remotes:Prune remote branches'
    'rebase-interactive:Interactive rebase'
    'rebase-squash:Rebase and squash'
    'recover:Recover lost commits'
    'refresh:Refresh repository'
    'release:Manage GitHub releases'
    'rescue:Rescue lost work'
    'resolve:Resolve conflicts'
    'restore:Restore files'
    'squash:Squash commits'
    'stash:Manage git stashes'
    'switch:Interactively switch between Git branches'
    'sync:Sync with remote'
    'sync-fork:Sync fork with upstream'
    'tag:Manage git tags'
    'undo:Undo git operations'
    'version:Show version'
    'workflow:Manage GitHub workflows'
    'worktree:Manage git worktrees'
)

local -a branch_subcommands
branch_subcommands=(
    'cleanup:Delete merged branches'
    'compare:Compare two branches'
    'create:Create a new branch'
    'protect:Protect a branch via GitHub API'
    'rename:Rename a branch'
    'sync:Sync current branch with remote'
)

local -a gist_subcommands
gist_subcommands=(
    'clone:Clone a gist'
    'create:Create a new gist'
    'delete:Delete a gist'
    'list:List your gists'
    'view:View a gist'
)

local -a issue_subcommands
issue_subcommands=(
    'assign:Assign an issue'
    'close:Close an issue'
    'comment:Comment on an issue'
    'create:Create a new issue'
    'edit:Edit an issue'
    'label:Label an issue'
    'list:List issues'
    'reopen:Reopen an issue'
    'view:View an issue'
)

local -a notification_subcommands
notification_subcommands=(
    'list:List notifications'
    'mark-read:Mark notifications as read'
    'subscribe:Subscribe to notifications'
    'unsubscribe:Unsubscribe from notifications'
)

local -a org_subcommands
org_subcommands=(
    'members:List organization members'
    'permissions:Check permissions'
    'repos:List organization repositories'
    'teams:List organization teams'
)

local -a pr_subcommands
pr_subcommands=(
    'close:Close a pull request'
    'comment:Comment on a pull request'
    'create:Create a new pull request'
    'list:List pull requests'
    'merge:Merge a pull request'
    'view:View a pull request'
)

local -a release_subcommands
release_subcommands=(
    'create:Create a release'
    'delete:Delete a release'
    'draft:Create a draft release'
    'edit:Edit a release'
    'list:List releases'
    'publish:Publish a release'
    'view:View a release'
)

local -a repo_subcommands
repo_subcommands=(
    'branches:List repository branches'
    'collaborators:List collaborators'
    'info:Show repository info'
    'settings:Show repository settings'
    'topics:Manage repository topics'
    'update:Update repository settings'
    'webhooks:List webhooks'
)

local -a stash_subcommands
stash_subcommands=(
    'apply:Apply a stash without removing it'
    'create:Create a new stash'
    'drop:Remove a stash'
    'list:List all stashes'
    'pop:Apply and remove a stash'
    'show:Show stash contents'
)

local -a tag_subcommands
tag_subcommands=(
    'create:Create a new tag'
    'delete:Delete a tag'
    'list:List all tags'
    'push:Push a tag to remote'
    'release:Create a GitHub release from a tag'
)

local -a workflow_subcommands
workflow_subcommands=(
    'approve:Approve a workflow'
    'cancel:Cancel a workflow'
    'list:List workflows'
    'logs:View workflow logs'
    'run:Run a workflow'
    'status:Show workflow status'
    'view:View workflow details'
)

_githelper() {
    local context state line
    local -a values

    _arguments -C \
        '(-h --help)'{-h,--help}'[Show help]' \
        '(--debug)'--debug'[Enable debug logging]' \
        '(--config)'--config'[Config file path]' \
        '1: :->command' \
        '*::arg:->args'

    case $state in
        command)
            _describe 'commands' commands
            ;;
        args)
            case $words[1] in
                branch)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->branch_args'
                    case $state in
                        subcommand)
                            _describe 'branch subcommands' branch_subcommands
                            ;;
                        branch_args)
                            case $words[2] in
                                cleanup)
                                    _arguments '--remote[Also delete remote branches]'
                                    ;;
                                compare)
                                    _arguments \
                                        '1:branch1:_git_branches' \
                                        '2:branch2:_git_branches'
                                    ;;
                                create)
                                    _arguments \
                                        '--switch[Switch to new branch]: :->switch_flag' \
                                        '-s[Switch to new branch]: :->switch_flag' \
                                        '1:branch name:->branch_name'
                                    ;;
                                protect|rename)
                                    _arguments '1:branch:_git_branches'
                                    ;;
                                rename)
                                    _arguments \
                                        '--force[Force rename]' \
                                        '--remote[Also update remote]' \
                                        '1:old name:_git_branches' \
                                        '2:new name:'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                gist)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->gist_args'
                    case $state in
                        subcommand)
                            _describe 'gist subcommands' gist_subcommands
                            ;;
                        gist_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--public[Make gist public]' \
                                        '-p[Make gist public]' \
                                        '--description[Gist description]:description:' \
                                        '-d[Gist description]:description:' \
                                        '--file[Additional file]:file:_files' \
                                        '-f[Additional file]:file:_files' \
                                        '1:file:_files'
                                    ;;
                                view|delete|clone)
                                    _arguments '1:gist id:'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                issue)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->issue_args'
                    case $state in
                        subcommand)
                            _describe 'issue subcommands' issue_subcommands
                            ;;
                        issue_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--title[Issue title]:title:' \
                                        '-t[Issue title]:title:' \
                                        '--body[Issue description]:body:' \
                                        '-b[Issue description]:body:' \
                                        '--labels[Labels]:labels:' \
                                        '--assign[Assignee]:assignee:'
                                    ;;
                                list)
                                    _arguments \
                                        '--state[Filter by state]:state:(open closed all)' \
                                        '-s[Filter by state]:state:(open closed all)'
                                    ;;
                                comment)
                                    _arguments \
                                        '--message[Comment message]:message:' \
                                        '-m[Comment message]:message:' \
                                        '1:issue number:'
                                    ;;
                                view|close|reopen|edit|assign|label)
                                    _arguments '1:issue number:'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                notification)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->notification_args'
                    case $state in
                        subcommand)
                            _describe 'notification subcommands' notification_subcommands
                            ;;
                        notification_args)
                            case $words[2] in
                                list)
                                    _arguments \
                                        '--all[Show all notifications]' \
                                        '--participating[Show only participating]'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                org)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->org_args'
                    case $state in
                        subcommand)
                            _describe 'org subcommands' org_subcommands
                            ;;
                        org_args)
                            _arguments '--org[Organization name]:org:' '-o[Organization name]:org:'
                            ;;
                    esac
                    ;;
                pr)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->pr_args'
                    case $state in
                        subcommand)
                            _describe 'pr subcommands' pr_subcommands
                            ;;
                        pr_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--title[PR title]:title:' \
                                        '-t[PR title]:title:' \
                                        '--body[PR description]:body:' \
                                        '-b[PR description]:body:' \
                                        '--base[Base branch]:base:_git_branches' \
                                        '--draft[Create as draft]' \
                                        '--labels[Labels]:labels:' \
                                        '--reviewers[Reviewers]:reviewers:'
                                    ;;
                                list)
                                    _arguments \
                                        '--state[Filter by state]:state:(open closed all)' \
                                        '-s[Filter by state]:state:(open closed all)'
                                    ;;
                                merge)
                                    _arguments \
                                        '--method[Merge method]:method:(merge squash rebase)' \
                                        '-m[Merge method]:method:(merge squash rebase)' \
                                        '1:PR number:'
                                    ;;
                                view|close|comment)
                                    _arguments '1:PR number:'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                release)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->release_args'
                    case $state in
                        subcommand)
                            _describe 'release subcommands' release_subcommands
                            ;;
                        release_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--name[Release name]:name:' \
                                        '-n[Release name]:name:' \
                                        '--body[Release description]:body:' \
                                        '-b[Release description]:body:' \
                                        '--target[Target commitish]:target:_git_branches' \
                                        '--draft[Create as draft]' \
                                        '--prerelease[Mark as prerelease]' \
                                        '1:tag:_git_tags'
                                    ;;
                                edit)
                                    _arguments \
                                        '--name[Release name]:name:' \
                                        '-n[Release name]:name:' \
                                        '--body[Release description]:body:' \
                                        '-b[Release description]:body:' \
                                        '--draft[Mark as draft]' \
                                        '--prerelease[Mark as prerelease]' \
                                        '1:tag:_git_tags'
                                    ;;
                                view|delete|publish|draft)
                                    _arguments '1:tag:_git_tags'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                repo)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->repo_args'
                    case $state in
                        subcommand)
                            _describe 'repo subcommands' repo_subcommands
                            ;;
                        repo_args)
                            case $words[2] in
                                update)
                                    _arguments \
                                        '--description[Repository description]:description:' \
                                        '--private[Make repository private]' \
                                        '--public[Make repository public]' \
                                        '--homepage[Homepage URL]:homepage:' \
                                        '--has-issues[Enable issues]' \
                                        '--has-projects[Enable projects]' \
                                        '--has-wiki[Enable wiki]' \
                                        '--default-branch[Default branch]:branch:_git_branches' \
                                        '--archived[Archive repository]'
                                    ;;
                                topics)
                                    _arguments '--set[Set topics]:topics:'
                                    ;;
                                branches)
                                    _arguments '--protected[Show only protected branches]'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                stash)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->stash_args'
                    case $state in
                        subcommand)
                            _describe 'stash subcommands' stash_subcommands
                            ;;
                        stash_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--include-untracked[Include untracked files]' \
                                        '--message[Stash message]:message:' \
                                        '-m[Stash message]:message:'
                                    ;;
                                show|apply|drop|pop)
                                    _arguments '1:stash index:_git_stashes'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                tag)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->tag_args'
                    case $state in
                        subcommand)
                            _describe 'tag subcommands' tag_subcommands
                            ;;
                        tag_args)
                            case $words[2] in
                                create)
                                    _arguments \
                                        '--message[Tag message]:message:' \
                                        '-m[Tag message]:message:' \
                                        '--annotate[Create annotated tag]' \
                                        '--force[Force update]' \
                                        '1:tag name:'
                                    ;;
                                delete)
                                    _arguments \
                                        '--remote[Also delete on remote]' \
                                        '1:tag:_git_tags'
                                    ;;
                                push)
                                    _arguments \
                                        '--force[Force push]' \
                                        '1:tag:_git_tags'
                                    ;;
                                release)
                                    _arguments \
                                        '--name[Release name]:name:' \
                                        '--body[Release description]:body:' \
                                        '--target[Target commitish]:target:_git_branches' \
                                        '--draft[Create as draft]' \
                                        '--prerelease[Mark as prerelease]' \
                                        '1:tag:_git_tags'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                workflow)
                    _arguments \
                        '1: :->subcommand' \
                        '*::arg:->workflow_args'
                    case $state in
                        subcommand)
                            _describe 'workflow subcommands' workflow_subcommands
                            ;;
                        workflow_args)
                            case $words[2] in
                                run)
                                    _arguments \
                                        '--branch[Branch to run on]:branch:_git_branches' \
                                        '-b[Branch to run on]:branch:_git_branches' \
                                        '--ref[Ref to run on]:ref:_git_branches' \
                                        '--input[Workflow inputs]:input:' \
                                        '1:workflow name:'
                                    ;;
                                approve)
                                    _arguments \
                                        '--env[Environment name]:env:' \
                                        '-e[Environment name]:env:' \
                                        '1:workflow run id:'
                                    ;;
                                view|status|cancel|logs)
                                    _arguments '1:workflow run id:'
                                    ;;
                            esac
                            ;;
                    esac
                    ;;
                commit)
                    _arguments \
                        '--ai[Use AI to generate commit message]' \
                        '-a[Use AI to generate commit message]' \
                        '--no-edit[Skip editing]' \
                        '-n[Skip editing]' \
                        '--type[Commit type]:type:(feat fix docs style refactor test chore)' \
                        '-t[Commit type]:type:(feat fix docs style refactor test chore)'
                    ;;
                switch)
                    _arguments \
                        '--all[Show all branches]' \
                        '--sort[Sort by]:sort:(date name)'
                    ;;
                log)
                    _arguments \
                        '--all[Show all branches]' \
                        '--author[Filter by author]:author:' \
                        '--grep[Search commit messages]:grep:' \
                        '--graph[Show branch graph]' \
                        '--limit[Limit commits]:limit:' \
                        '--no-fzf[Disable fzf]' \
                        '--since[Show commits after date]:since:' \
                        '--stats[Show statistics]' \
                        '--until[Show commits before date]:until:'
                    ;;
            esac
            ;;
    esac
}

# Helper function for git branches
_git_branches() {
    local -a branches
    if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
        branches=($(git branch --format='%(refname:short)' 2>/dev/null))
        branches+=($(git branch -r --format='%(refname:short)' 2>/dev/null | sed 's|origin/||'))
        _describe 'branches' branches
    fi
}

# Helper function for git tags
_git_tags() {
    local -a tags
    if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
        tags=($(git tag -l 2>/dev/null))
        _describe 'tags' tags
    fi
}

# Helper function for git stashes
_git_stashes() {
    local -a indexes
    if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
        local stash_count=$(git stash list 2>/dev/null | wc -l | tr -d ' ')
        if [[ $stash_count -gt 0 ]]; then
            indexes=($(seq 0 $((stash_count - 1))))
            _describe 'stash indexes' indexes
        fi
    fi
}

_githelper "$@"

