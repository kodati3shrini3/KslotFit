<p align="center"><img src="assets/kslotfit-logo.png" alt="KslotFit" width="360"></p>

# KslotFit: GPU slots and monitor for LLMs

KslotFit helps you share **one NVIDIA GPU** between several pods on **K3s**, using NVIDIA GPU time-slicing.
It shows how your GPU memory is used today, helps you plan the slot sizes, changes the number of slots safely, and loads or unloads vLLM models into those slots.
It runs as a small window in your browser, on your own machine only.

## In short

| | |
|---|---|
| What it does | Shares one NVIDIA GPU between pods on K3s by time-slicing |
| Runs on | Linux. Tested on ARM64; x86-64 is untested |
| Get it | The Releases page of this repository, or build from source |
| Try it safely | `./kslotfit-linux-arm64 preflight` changes nothing |
| Languages | English, German, French |
| Status | Early pre-release `0.1.0-pre2` |

## What the name means

| Part | Meaning |
|---|---|
| **K** | The author's initial, and K3s (Kubernetes) |
| **s** | Slot |
| **Fit** | Fit your models into the slots |

## Read this first: what time-slicing is and is not

| Fact | What it means for you |
|---|---|
| Pods take turns on the GPU | Each slot gets a share of the time. Compute is split equally among the pods that are busy. |
| More slots do not give more compute | Two slots do not make the GPU twice as fast. |
| There is **no memory or fault isolation** between slots | One pod that takes too much memory can make another pod fail. KslotFit helps you plan memory so this is less likely, but it cannot prevent it. |
| Changing the slots restarts the NVIDIA device plugin | Do it in a quiet period. Pods may restart. KslotFit detects this and rolls back its own change, but it cannot undo a pod restart. |

Source: NVIDIA GPU Operator, time-slicing: https://docs.nvidia.com/datacenter/cloud-native/gpu-operator/latest/gpu-sharing.html

If you need strict walls between users, time-slicing is not the right tool.

## What you need

| Need | Detail |
|---|---|
| Linux | The machine that runs K3s and the GPU |
| Kubernetes (K3s) with the NVIDIA GPU Operator | With a time-slicing ConfigMap |
| `kubectl` and `nvidia-smi` | With cluster access |
| An NVIDIA GPU and enough memory | A memory pool of 32 GiB or more (a setting) |
| `sudo` | Needed to install and to apply a change |
| A web browser | The window opens in your browser on this machine |
| Go 1.26 or newer | Only to build from source. KslotFit uses only the Go standard library. |

## Quick start

### From the Releases page

Download `kslotfit-linux-arm64` (on Intel or AMD machines `kslotfit-linux-amd64`, which is untested), then:

```bash
# 1. Allow the downloaded file to run
chmod +x kslotfit-linux-arm64

# 2. Check that this machine can use KslotFit (read-only, changes nothing)
./kslotfit-linux-arm64 preflight

# 3. Install: choose a language number, then type install or yes (never touches the cluster)
sudo ./kslotfit-linux-arm64 install

# 4. Open the window in your browser
sudo kslotfit gui
```

### From source

```bash
# 1. Build the program from source (needs Go 1.26 or newer)
go build -o kslotfit .

# 2. Check that this machine can use KslotFit (read-only, changes nothing)
./kslotfit preflight

# 3. Install: choose a language number, then type install or yes (never touches the cluster)
sudo ./kslotfit install

# 4. Open the window in your browser (shows live numbers; sudo is needed to apply changes)
sudo kslotfit gui
```

Installing works while K3s is stopped: the cluster checks then show as warnings. Start K3s before you change slots.

Then open the address that `kslotfit gui` prints. The **Help** button in the window explains every step with pictures.

## Commands

| Command | What it does | Changes the cluster? |
|---|---|---|
| `kslotfit report` | Shows the state, the memory budget, a proposal and the risks (default) | No |
| `kslotfit preflight` | Checklist: can this machine use KslotFit safely | No |
| `kslotfit gui` | Opens the window | Only when you use Apply |
| `kslotfit install` | Creates the settings file and folders, and adds the icon | No |
| `kslotfit uninstall --confirm` | Removes the settings file, the program and the icon. Keeps backups and logs. | No |
| `kslotfit apply --replicas N --confirm` | Backup, set the number of slots, restart the plugin, check, roll back if needed | **Yes** |
| `kslotfit rollback --confirm` | Restores the newest backup | **Yes** |
| `kslotfit version` and `kslotfit help` | Version and short help | No |

## How it keeps changes safe

| Safeguard | What happens |
|---|---|
| Nothing changes without `--confirm` (or the Apply button) | Reading and planning never change anything |
| Backup before every change | The backup is read back and checked before the change starts |
| Automatic rollback | If the check after the change fails, the old value is restored |
| One rollback rehearsal first | A real change is refused until one rehearsal has passed on this machine (a setting, on by default) |
| Load check | A change is refused while the GPU has load. Cut the load first, or accept losing it explicitly. |

## What you see in the window

- **Performance:** memory and compute per slot, which pod uses which slot.
- **Slot plan:** the memory each workload gets plus a safety margin. A model that fits no planned slot gets its own **No slot** row with an explanation and a button to the slot sizes.
- **Load vLLM / Unload vLLM / Stop vLLM:** put a model into the smallest free slot that holds it. A model that fits no slot runs in a slot called **Extra**, outside your plan.
- **Settings:** slot sizes and other values, in plain boxes.
- **Apply:** the numbered steps for a slot change, with the rollback described above.
- **Help:** twelve step-by-step topics in the order you would use the tool.

## Settings

The settings file is `/etc/kslotfit/kslotfit.json`. A missing file means "use the defaults". The Settings tab in the window edits the values you use most; every value can also be edited in the file.

| Setting | Default | Meaning |
|---|---|---|
| `reserveGiB` | 20 | Memory kept free for the system and CPU-side services |
| `marginGiB` | 0.5 | Safety margin kept free around every planned workload |
| `minPoolGiB` | 32 | Smallest memory pool on which KslotFit may be used |
| `greenPercent` / `redPercent` | 70 / 80 | Green zone ends at 70 percent of the pool, red zone starts at 80 percent |
| `hardMaxSlots` | 6 | Upper limit for the slot count KslotFit suggests |
| `listenAddress` | local address | Where the window is reached |

## Tested on

An NVIDIA GPU with shared memory, running K3s with the NVIDIA GPU Operator. KslotFit is an early version (`0.1.0-pre2`). Other setups are untested, so run `kslotfit preflight` and read its checklist first. Kubernetes distributions other than K3s are not tested.

## Tests

| Folder | What is in it |
|---|---|
| `*_test.go` | Unit tests. Run them with `go test ./...`. |
| `regessionTesting/` | Shell scripts for plan arithmetic and apply and rollback safety. Read-only by default. |
| `smokeAndLoadTesting/` | Smoke test and load tests against the window and a running model. Read-only by default. |

## Licence

The code is licensed under the **Mozilla Public License 2.0**, see [`LICENSE`](LICENSE).

| | |
|---|---|
| In short | You may use, change and share the code, also commercially. Changes to KslotFit's own files must stay under the MPL-2.0 when you share them. You may combine the code with other code under other terms. |
| Names and logos | **Not** covered by the code licence. See [`TRADEMARKS.md`](TRADEMARKS.md). |

Copyright 2026 Shrinivas Kodati.

Developed by Shrinivas Kodati + Claude.
