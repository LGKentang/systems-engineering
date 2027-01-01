today i learned that defer does the cleanup call for me before the function ends, the usefulness depends on how far i want to use the same context in the code
- defer is not useful for cleanup if the context is already over
- it is useful when engineers are using the same context, but we want to clean it up at the end
- what needs to be checked is the path of the execution, if we defer but lets say the code ends it early, given it ends with `os.Exit` that defer is never called because the programs exits.
  - but if its the case the return, the defer will execute in the end of the function, so as long as the end of the function is still reachable, whatever path you do in the function doesn't matter (except os exit or program termination).
  - if defer is really needed before that happens, i suggest reviewing the paths

today i also learned that the error pattern in Go is very useful when reading reviews or working with other developers, we know exactly when a function might return an error and go ensures we deal with it but only by checking if its used or not, the behaviour still is the responsibility of the developers hands

