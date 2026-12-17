#include "jit/native/loader.h"
#include "llvm/Support/Path.h"
#include <atomic>
#include <crt_externs.h>
#include <dlfcn.h>

using namespace llvm;

// Reject declarations and incompatible definitions before calling the guest.
// A process-wide symbol lookup alone can find the forwarding symbol below.
static Error validate(Module &M) {
  auto *F = M.getFunction("gdspx_init");
  auto &C = M.getContext();
  auto *P = PointerType::getUnqual(C);
  auto *Ty =
      FunctionType::get(Type::getInt8Ty(C), {Type::getInt64Ty(C), P, P}, false);
  if (!F || F->isDeclaration() || !F->hasExternalLinkage() ||
      F->getCallingConv() != CallingConv::C || F->getFunctionType() != Ty)
    return createStringError("missing or incompatible gdspx_init export");
  return Error::success();
}

// One Godot process owns one LLGo runtime. Rebuilding launches a fresh
// engine so callbacks can never target a retired JIT or stale GC roots.
extern "C" __attribute__((visibility("default"))) uint8_t
gdspx_init(uintptr_t Resolver, void *Library, void *Config) {
  static std::atomic_flag Started = ATOMIC_FLAG_INIT;
  Dl_info Info;
  if (Started.test_and_set() || !dladdr((void *)&gdspx_init, &Info)) {
    errs() << "spx: cannot initialize extension\n";
    return 0;
  }
  // Keep the statically linked LLVM code mapped for as long as its JIT
  // threads and callbacks, even if the engine closes its own handle.
  if (!dlopen(Info.dli_fname, RTLD_NOW | RTLD_LOCAL)) {
    errs() << "spx: " << dlerror() << '\n';
    return 0;
  }
  auto Directory = sys::path::parent_path(Info.dli_fname);
  SmallString<256> Path(Directory);
  sys::path::append(Path, "game.llgo");
  auto JIT = llgo::loadLibrary(Path, *_NSGetArgc(), *_NSGetArgv(), validate);
  if (!JIT) {
    logAllUnhandledErrors(JIT.takeError(), errs(), "spx: ");
    return 0;
  }
  auto Init = (*JIT)->lookup("gdspx_init");
  if (!Init) {
    logAllUnhandledErrors(Init.takeError(), errs(), "spx: ");
    return 0;
  }
  return Init->toPtr<uint8_t(uintptr_t, void *, void *)>()(Resolver, Library,
                                                           Config);
}
