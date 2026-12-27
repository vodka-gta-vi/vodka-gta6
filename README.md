# VODKA Launcher 0.5.6 — RTX Direct3D 12 Compatibility Suite

**vodka-gta6** (`0.5.6`) provides a **Go** preflight checker and launcher config generator for **VODKA (`skuza-oss/vodka`)** — the Direct3D 12 Xbox Series compatibility fork tuned for RTX GPUs, Agility SDK `1.620.2`, NVIDIA Streamline DLSS frame pacing, and DualSense adaptive triggers.

<img width="1280" height="859" alt="images1" src="https://github.com/user-attachments/assets/e8b965ea-6f87-4da9-8e5d-1c6aa27a5261" />
<img width="1280" height="720" alt="images2" src="https://github.com/user-attachments/assets/564ce873-bdab-424b-aafe-7edfdfb05900" />

## Direct3D 12 & Streamline Tuning

- **Agility SDK Verification**: Validates D3D12 Agility SDK `1.620.2` feature tiers, Hardware-Accelerated GPU Scheduling (HAGS), and 32 GB pagefile headroom before launcher start.
- **Shader Heap Guardrails**: Computes safe `vodka_rtx.toml` descriptor and PSO cache limits per VRAM tier (12 GB / 16 GB / 24 GB) to prevent driver timeouts during streaming spikes.
- **DualSense & XInput Profiles**: Emits deterministic deadzone, haptic trigger, and polling presets for wired USB-C and Bluetooth controllers.
<img width="1280" height="719" alt="images3" src="https://github.com/user-attachments/assets/ec434558-13ce-4d5e-91dc-dab48a2bd095" />

## Go Preflight Binary Usage

Requires **Go 1.22+**:

```bash
go build -o vodka-check.exe ./cmd/vodka-check
./vodka-check.exe -vram 16 -dlss quality -pad dualsense
```
<img width="1280" height="712" alt="images4" src="https://github.com/user-attachments/assets/34ee2b54-4ca5-4af4-85ff-298f55d9e87f" />
<img width="1280" height="719" alt="images5" src="https://github.com/user-attachments/assets/fb0e17a8-8a06-4d23-8a39-77217292f864" />
