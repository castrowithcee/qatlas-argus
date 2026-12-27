---
title: Vault
order: 4
keywords: [vault, secret, password, token, Git token, key, passphrase, recovery, unlock, lock, test values]
screens: [settings/vault, dialog/vault.form, dialog/vault.recovery, dialog/vault.lock]
---
# Vault

The vault is voluntary. It keeps secret values for tests, such as test passwords and test keys, and the tokens of Git accesses, encrypted on this device. Only test values and Git tokens belong here, no production values. Git tokens are managed under Settings, Git accesses; deleting the vault deletes them too. It belongs to this device, also while you look at a host.

{new} adds a value, and the first one creates the vault with a passphrase. An entry has a unique name, an environment variable, a comment and the projects it is for, or all projects. No screen ever shows a stored value.

The page lists the state of the vault and its settings above the entries. {enter} does what the marked row names, such as unlock, lock, change the lock time or the passphrase, or edit an entry, which can replace its value too. {delete} deletes the marked entry. The command line has every step, also replacing a value.

- Every change asks for the passphrase, also while the vault is unlocked. Locking does not.
- The recovery key is shown once. It sets a new passphrase if you forgot it.
- **Stays unlocked** keeps a machine key in a file of the data directory, so the vault opens without the passphrase, also after a restart. Locking removes that key first.
- A forgotten passphrase and a lost recovery key leave only deleting the vault.

## What the vault does not protect against

Tests run as your user. The vault protects copies and backups without the machine key, and against showing a value by accident. It does not protect against a targeted attack by a program of your user. A backup of the whole data directory with a machine key holds both.

The names, variables, comments and assignments of the entries lie beside the vault in plain text, readable only by your user, so that they can be listed while the vault is locked.

`qargus help test-values` and `qargus vault --help` have the details.
