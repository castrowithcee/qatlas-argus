// Package overview puts together what needs attention across all projects: the runs that run and wait, the
// recipes whose last verdict is a failure, and the projects over their code limits.
//
// Read gives the part that the database answers at once. Check measures the code of one project and takes its
// own context, so a surface can run the projects one by one in the background and cancel them; a project that
// is missing or fails to be read has a state of its own and holds back no other.
package overview
