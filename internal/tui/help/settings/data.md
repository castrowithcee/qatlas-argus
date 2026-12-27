---
title: Data
order: 3
keywords: [data, retention, logs, history, clean up, prune, disk, files, space]
screens: [settings/data, form/settings/data]
---
# Data

How long this machine keeps the data of qargus.

- **Logs:** days until the log of a run is deleted.
- **History:** days until a run with its results is deleted.
- **Cache:** days without a run until the cache of a project is deleted.
- **Files per run:** MB the files of one run may take. Above that qargus removes the largest first when the run ends.

The latest run of each project, recipe and ref always stays, with its log and files, and so does every run that waits or runs. Mirrors of projects that are no longer registered and left-over checkouts go too. Only the data directory of qargus is touched.

The service cleans up by itself, and without a service qargus does it after a test run, at most once a day. {prune} cleans up now and shows what was deleted and how much space it freed.

Below the form stands the space the data takes, in total and by kind.

The default stands beside each value. Type `default` to return to it.

- {save} saves. A refused value stays in the form with the reason.
- {back} leaves the form. With changes it asks first.

`qargus retention --help` has the details.
