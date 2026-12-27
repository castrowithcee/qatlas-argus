---
title: Git accesses
order: 4
keywords: [git, access, private repository, token, credential helper, HTTPS, expires]
screens: [settings/git, form/settings/git, dialog/access.remove]
---
# Git accesses

qargus uses no SSH agent. A Git access says how it reaches private repositories of one server over HTTPS, also for a remote with an SSH address. It stores no token: the credential helper of the access gives it. The accesses belong to this device, also while a host is in use.

- {new} adds an access, {enter} changes the marked one, {delete} removes it after asking.
- {access.check} asks for the projects on its server with the marked access. The outcome stands below the list.
- **Applies to:** owners or repositories, separated by commas, such as `acme` or `customer/shop`. Empty means the whole server.
- **Credential helper:** as `credential.helper` of Git takes it. Sign in with the program first.
    - GitHub CLI: `!gh auth git-credential`
    - GitLab CLI: `!glab auth git-credential`
    - Git Credential Manager: `manager`
- **Expires:** the overview warns 14 days before and afterwards.

## Which access a project uses

The one assigned in the Settings of the project, else the most exact match of server and path: a repository before an owner before the whole server. Two equally exact ones: none is used.

Two accounts on one server need two accesses with different paths and user names. Git Credential Manager keeps them apart by the user name. `gh` and `glab` hand out one account per server only.

## The token

Use a token that can only read the repositories. Tests run as the same user as qargus: they can ask the same credential helper and get the token.

`qargus help private-repositories` has the details.
