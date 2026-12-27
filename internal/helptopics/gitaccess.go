package helptopics

const privateRepositories = `The qargus service uses no SSH agent. To query and fetch a private repository it uses a Git access: a
named server, optionally some paths on it, and where the token comes from. qargus then fetches over
HTTPS, also for a remote with an SSH address. The token comes from one of two sources:
- a credential helper of Git, which keeps the token itself. qargus never sees it;
- the vault of qargus, which keeps it encrypted (see qargus help test-values).

Token in the vault
    qargus git-access add --name work --server github.com --token
The token is typed hidden, never given as an argument or variable. The first token or test value
creates the vault. qargus git-access set work --token replaces it, --remove-token takes it out, and
--helper switches to a helper; --token on an access with a helper switches the other way. Removing
the access removes its token. Each of these needs the passphrase of the vault, and list and show
only say whether a token is stored.

Use a token that may only read, and only the repositories needed. The user name sent with it is
x-access-token, which GitHub and GitLab accept; set --user where a server wants another one, such as
your account name. The token is bound to the server of the access: a new address needs the token
again, and redirects are never followed.

While the vault is locked, queries through such an access pause with a message at the project and
nothing is missed; a run by hand that needs the token stops with vault-locked. Every query with a
token counts as a use of the vault, so queries that come more often than its lock time keep it open.

Add an access with a credential helper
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

The expiry
Set --expires so the overview warns you 14 days before the token ends. Tests run as the same user as
qargus: they can ask the same credential helper and get the token. The vault does not protect against
a targeted attack by a program of that user either.

Agents may list, show and check the accesses and assign an existing one to a project. They do not see
the helper, and of a token only whether one is stored.`
