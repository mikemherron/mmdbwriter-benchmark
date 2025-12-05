A simple benchmarking script for the mmdbwriter Go library. It adds ~8 million stub network records, records the time taken, and captures memory and CPU profiles for both the insert stage and final writing stage.

## Usage

```
go run main.go

Inserted 0 of 8388608 networks
Inserted 1000 of 8388608 networks
Inserted 2000 of 8388608 networks
Inserted 3000 of 8388608 networks
Inserted 4000 of 8388608 networks
...
...
Inserted 8387000 of 8388608 networks
Inserted 8388000 of 8388608 networks
writing database...
Finished
--------------------------------
2025/12/05 20:13:33 Insert duration (s): 1m18.716547541s
2025/12/05 20:13:33 Write duration (s): 46.463760666s
2025/12/05 20:13:33 Total duration (s): 2m5.180308207s
```