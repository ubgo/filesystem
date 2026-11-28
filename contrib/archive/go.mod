// Module archive reads user-uploaded zip and tar archives under limits. A
// separate module so an application that never accepts archives never
// compiles an archive walker, and so the core stays free of it.
module github.com/ubgo/filesystem/contrib/archive

go 1.26.0

require github.com/ubgo/filesystem v0.1.0
