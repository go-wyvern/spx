package ispx

// Register the guest facade under a sibling of SPX's real packages. Registering
// the root module would hide its shared pure-Go code from the guest compiler.
const guestPath = "github.com/goplus/spx/v4/llgo"
