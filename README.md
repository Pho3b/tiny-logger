<p align="center">
  <img src="assets/logo.png" alt="Tiny Logger" width="300">
</p>

## Overview

A fast, lightweight, zero-dependency logging solution for Go applications that prioritizes performance and simplicity.  

This library is extremely optimized to log loosely-typed data (interfaces), so you won't have to specify concrete types before logging.  

I know that higher raw speed can be reached using other Go logging solutions, but when I created tiny-logger, I wanted to build something as fast as possible without compromising on simplicity of use.  
There are many projects that can benefit from having a logging library that is compact, fast, easy to use, and simple to modify.  
Since the codebase is so small, it won't take long for you to understand it and modify it at will.

The library itself is dependency-free and compatible with **Go version 1.21.x** and above
(it relies on `bytes.Buffer.AvailableBuffer`, introduced in Go 1.21).

> The third-party benchmark comparison lives in its own module under [test/comparison](./test/comparison)
> so that `zerolog`/`zap`/`logrus` never leak into the main module's dependency graph. Running that
> comparison requires a more recent Go toolchain (see its `go.mod`).

## Key Features

- **Lightweight**: The library has no dependencies, the code you see is all that runs.  
    NOTE: The only dependencies you'll see in the `go.mod` file are not included in the final binary since they are only used in `_test` files.
- **Simplicity**: I designed the API to have a minimal learning curve. You'll set it up in seconds.
- **Performance**: The library is benchmarked to be very fast. It implements custom JSON and YAML marshaling
  specifically optimized for logging
  - Up to 1.4x faster JSON marshaling than `encoding/json`
  - Up to 5x faster YAML marshaling than `gopkg.in/yaml.v3`
- **Color Support**: Built-in ANSI color support for terminal output.
- **Concurrent logging**: A single configured logger can be shared across goroutines and used to log
  concurrently. The cached date/time is kept up to date through atomic operations.
  NOTE: configuration setters (`SetEncoder`, `AddDateTime`, `SetLogFile`, ...) are not synchronized,
  so configure the logger before sharing it across goroutines rather than reconfiguring it while logging.
- **Any output**: Logs go to stdout/stderr by default, or to any `*os.File` / `io.Writer` via `SetLogFile` / `SetOutput`.  
  NOTE: to stay fast the logger does not lock around the write, so concurrent logging is only as safe as the writer.
  Common destinations (`os.Stdout`, `os.Stderr`, any `*os.File`, `net.Conn`) are safe. In-memory writers such as
  `bytes.Buffer` are not, for those, enable buffering or guard the writer with your own mutex.
- **Optional buffering**: `EnableBuffering(true)` batches log lines in memory and writes them with a single syscall,
  removing the per-line write that dominates logging cost (see the buffered benchmark below).
- **Time-Optimized**: Efficient date/time formatting with minimal allocations.
- **Memory-Efficient**: Heap allocations and log sizes are kept to a minimum to avoid triggering the garbage collector.

## Use Examples

````go
/******************** Basic Logging methods usage ********************/
logger := logs.NewLogger()
logger.Warn("my warning test") // stdout: 'WARN: my warning test'
logger.Info("my", "info", "test", 2) // stdout: 'INFO: my info test 2'
logger.Debug("hey", "check this", "debug") // stdout: 'DEBUG: hey check this debug'
logger.Error("here is the error") // stderr: 'ERROR: here is the error'

/******************** Configuration setup example ********************/
logger := logs.NewLogger().
    SetLogLvl(ll.DebugLvlName).
    EnableColors(true).
    AddTime(true).
    AddDate(true)

logger.Warn("This is my Warn log") // stdout: WARN [03/11/2024 18:35:43]: This is my Warn log

logger.SetEncoder(shared.JsonEncoderType)
logger.Debug("This is my Debug log") // stdout: {"level":"DEBUG","datetime":"03/11/2024 18:35:43","msg":"This is my Debug log"}

logger.AddTime(false)
logger.Debug("This is my Debug log") // stdout: {"level":"DEBUG","date":"03/11/2024","msg":"This is my Debug log"}

/******************** Logging to a file example ********************/
file, err := os.OpenFile("./my-out-file.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
if err != nil {
    println("ERROR: cannot open out file", err)
}

logger := logs.NewLogger().SetLogFile(file) // From this point on loggers logs will be redirected to the file
logger.Debug("This is my Debug log", "Test arg")

logger.CloseLogFile() // Flushes buffered logs (if any) and closes the file

/******************** Logging to any io.Writer example ********************/
var buf bytes.Buffer
logger := logs.NewLogger().SetOutput(&buf) // Every log level is now written to 'buf'
logger.Info("captured")                     // buf: 'INFO: captured\n'

/******************** Buffered output example ********************/
// Buffering accumulates lines in a 64KB in-memory buffer and writes them in a single syscall
// when the buffer fills up or Flush() is called, making each log call a lot cheaper.
//
// Trade-off: lines are not visible until flushed and are lost if the program crashes before a flush, 
// so always 'defer logger.Flush()'. FatalError and CloseLogFile flush automatically.
// Without an explicit output only the stdout levels are buffered, errors still go straight to stderr.
logger := logs.NewLogger().SetLogFile(file).EnableBuffering(true)
defer logger.Flush()

logger.Info("buffered log") // Stays in memory until the buffer is full or Flush() is called

/******************** Date Time Formatting example ********************/
// Date/time are only rendered when enabled via AddDate / AddTime / AddDateTime.
logger := logs.NewLogger().AddDateTime(true).ShowLogLevel(false).SetDateTimeFormat(shared.IT)
logger.Debug("This is my Debug log", "Test arg") // stdout: [03/11/2024 18:35:43]: This is my Debug log Test arg
logger.SetDateTimeFormat(shared.US)
logger.Debug("This is my Debug log", "Test arg") // stdout: [11/03/2024 06:35:43 PM]: This is my Debug log Test arg
logger.SetDateTimeFormat(shared.UnixTimestamp)
logger.Debug("This is my Debug log", "Test arg") // stdout: [1690982143]: This is my Debug log Test arg
````

## Benchmarks

1. Benchmarks of the **loggers-comparison-benchmark** in  [Makefile](./Makefile)  

    **NOTE:** These benchmarks intentionally log loosely-typed data across all four compared libraries.  
    As mentioned above, libraries like **zerolog** can achieve higher performance when logging strictly-defined data types.  
    However, since high-speed typed logging was not the primary goal of **tiny-logger**, I wanted to evaluate how it performs against industry-standard libraries when handling arbitrary data types.

    - **OS:** Linux
    - **Arch:** AMD64
    - **CPU:** 12th Gen Intel(R) Core(TM) i9-12900K

    | Logger | Iterations | Time / Op | Bytes / Op | Allocs / Op |
    | :--- | :--- | :--- | :--- | :--- |
    | **TinyLogger** | 17,625,723 | **339.9 ns** | **88 B** | **2** |
    | Zerolog | 12,983,034 | 460.2 ns | 232 B | 5 |
    | Zap | 10,391,967 | 578.3 ns | 136 B | 2 |
    | Logrus | 3,607,248 | 1692 ns | 1241 B | 21 |

    - **OS:** Darwin (macOS)
    - **Arch:** AMD64
    - **CPU:** VirtualApple @ 2.50GHz

    | Logger | Iterations | Time / Op | Bytes / Op | Allocs / Op |
    | :--- | :--- | :--- | :--- | :--- |
    | **TinyLogger** | 6,091,185 | **972.9 ns** | **88 B** | **2** |
    | Zerolog | 4,922,115 | 1220 ns | 232 B | 5 |
    | Zap | 3,938,301 | 1517 ns | 136 B | 2 |
    | Logrus | 1,814,809 | 3291 ns | 1241 B | 21 |

2. Benchmarks of the **encoders-benchmark** command contained in the [Makefile](./Makefile)

    - **OS:** Linux
    - **Arch:** AMD64
    - **CPU:** 12th Gen Intel(R) Core(TM) i9-12900K

    | Logger | Iterations | Time / Op | Bytes / Op | Allocs / Op |
    | :--- | :--- | :--- | :--- | :--- |
    | DefaultEncoder DisabledProperties | 18336217 | 298.7 ns | 88 B | 2 |
    | DefaultEncoder EnabledProperties | 18336217 | 334.3 ns | 88 B | 2 |
    | JsonEncoder DisabledProperties | 17974824 | 316.0 ns | 88 B | 2 |
    | JsonEncoder EnabledProperties | 17488896 | 344.2 ns | 88 B | 2 |
    | YamlEncoder DisabledProperties | 17625220 | 342.8 ns | 88 B | 2 |
    | YamlEncoder EnabledProperties | 16005187 | 373.3 ns | 88 B | 2 |

3. Effect of **buffering** (`EnableBuffering(true)`), `JsonEncoder EnabledProperties` with and without it

    - **OS:** Darwin (macOS)
    - **Arch:** ARM64
    - **CPU:** Apple Silicon

    | Logger | Iterations | Time / Op | Bytes / Op |
    | :--- | :--- | :--- | :--- |
    | JsonEncoder EnabledProperties | 1213141 | 1944 ns | 88 B |
    | **JsonEncoder EnabledProperties Buffered** | 17684002 | **132.3 ns** | **88 B** |

    The gap is the cost of one `write` syscall per log line, which is much higher on macOS than on Linux
    (expect roughly 3x on Linux rather than 15x).

## Contributing

Contributions to this project are very welcome, here's how you can do it:

  1. Fork the repository
  2. Clone your fork
  3. Create a new branch
    ```bash git checkout -b your-feature-name```
  4. Local Tests  
    Take a look at the [Makefile](./Makefile).  
    You can use the commands provided to run `test`, check the `test-coverage` and monitor the library's `benchmarks`.

## License

MIT License—see [LICENSE](https://mit-license.org/) file for details  
