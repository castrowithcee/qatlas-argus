package helptopics

// Ports is the text of the help topic ports.
const Ports = `Tests that start services, such as an app and a mail server, bind ports. Fixed ports collide as soon as two
runs are active at the same time. A project can ask qargus for free ports for each run instead.

Set it with qargus project set <project> --ports <n> (or in the settings of the project in the terminal
interface). n is 0 to 10. 0, the default, gives no ports.

What a run gets
A run of the project gets n TCP ports on 127.0.0.1 as the variables QARGUS_PORT_1 to QARGUS_PORT_<n> in its
environment. Runs that are active at the same time on this machine get different ports, also when they are
started by different processes. qargus takes the ports from 20000 to 29999 and tests each one with a short bind
on 127.0.0.1 before it gives it out. On Windows that test also skips ports the system has reserved. A run keeps
its ports until it has ended, also as cancelled, failed or lost; then they can be given out again.

Use them with a default, so the recipe runs without qargus too

    app --port "${QARGUS_PORT_1:-3000}" --smtp-port "${QARGUS_PORT_2:-1025}"

The remaining race
qargus tests a port before the recipe starts. Between that test and the moment the service of the recipe
binds the port, another program can take it. qargus cannot prevent this. Start the service as early as
possible in the recipe.`
