package helptopics

const privateRepositories = `The qargus service uses no SSH agent. To query and fetch a private repository it uses a Git access: a
named server, optionally some paths on it, and a credential helper of Git. qargus then fetches over
HTTPS, also for a remote with an SSH address. It stores no token: Git asks the helper for it.

Add an access
Only a person at a terminal can add, change or remove one. Sign in with the program first, as qargus
never asks for a password. The service has to find the program in its search path (see
qargus service status); run qargus service install again after installing one.

With the GitHub CLI (gh):
    qargus git-access add --name work --server github.com --helper '!gh auth git-credential'

With the GitLab CLI (glab):
    qargus git-access add --name client --server gitlab.example.com --helper '!glab auth git-credential'

With Git Credential Manager:
    qargus git-access add --name forge --server git.example.com --helper manager --user sam

In cmd.exe, write the helper in double quotes. Any other program that speaks the protocol of
git credential works too.

Two accesses on one server
Give each the paths it is for. The more exact path wins: a repository before an owner before the whole
server.
    qargus git-access add --name private --server github.com --helper manager --user sam
    qargus git-access add --name company --server github.com --path acme --helper manager --user sam-acme
Git Credential Manager keeps several accounts of one server apart by their user name, so give --user on
each of these accesses. gh returns the token of its active account only and refuses another user name,
and glab holds one account per server and refuses another user name too: use neither of them for two
accounts of the same server side by side. With glab, leave --user unset.

Which access a project uses
The one assigned with qargus project set <project> --git-access <access>, else the most exact match of
server and path. Two equally exact ones: none is used, and qargus names both. A failing access is never
replaced by another one or by SSH. qargus project show <project> says which access is used and why,
qargus git-access check <access> or check --project <project> tries them.

Redirects are never followed. Where HTTPS has another host or port than the remote, such as a port of
its own, give --address https://host:port.

The token
Use a token that can only read the repositories, and set --expires so the overview warns you 14 days
before. Tests run as the same user as qargus: they can ask the same credential helper and get the token.

Agents may list, show and check the accesses and assign an existing one to a project. They do not see
the helper.`
