> [!WARNING]
> **This is a fork** of [mtrossbach/noah-mqtt](https://github.com/mtrossbach/noah-mqtt). It was modified with the help of [Claude](https://claude.com/claude-code) (Anthropic's AI assistant) so that timeouts and read errors from the Growatt servers have less impact and the container runs more reliably:
>
> - Failed requests to Growatt (e.g. `EOF`, timeouts, expired sessions) are retried with increasing wait times instead of being dropped or crashing the container. A failed re-login no longer stops the container.
> - The HTTP timeout was raised from 10 s to 30 s. Timeout and retries can be configured via `GROWATT_HTTP_TIMEOUT`, `GROWATT_RETRY_ATTEMPTS` and `GROWATT_RETRY_DELAY`.
> - Device discovery at startup is repeated until a device is found. Previously, an error at startup (e.g. empty history shortly after midnight) left the container running without polling any device.
> - A `docker-compose.yml` with `restart: unless-stopped` and a workflow that publishes the image to `ghcr.io/dominikvogel/noah-mqtt` were added.
> - Security updates: dependencies with known vulnerabilities were updated (`paho.mqtt.golang` v1.5.2, `golang.org/x/net` v0.65.0), and the image is now built with Go 1.26, which still receives security patches. The image is rebuilt automatically on the 1st of every month to pick up Go and certificate updates.
> - Before every image build, the tests and [`govulncheck`](https://go.dev/doc/tutorial/govulncheck) run. If the code calls a function with a known vulnerability, the build stops and no new image is published.
>
> For the original project and support, please refer to the upstream repository.

> [!IMPORTANT]  
> TLDR; 🎉 noah-mqtt has been updated to (hopefully!) mitigate Growatt IP bans for most users with v0.0.29!  A new `web` API mode using Growatt's website APIs is now available via the `GROWATT_API_MODE` configuration parameter. The default mode is `web+app` (web API for data, app API for parameters). The default fetch frequency has also been increased to 30 seconds. The default fetch frequency for detail data has been increased to 180 seconds.

> [!NOTE] 
> Previously, noah-mqtt relied solely on Growatt's App APIs for data retrieval and parameter settings. Growatt has implemented IP blocking measures that significantly impact access to these App APIs.
> 
> This update (v0.0.29) introduces the web API mode, which fetches data through Growatt's website APIs. While these Web APIs are currently less strictly affected by IP blocking, it's important to understand that this update DOES NOT directly unblock existing IP bans.
> 
> Crucially, parameter settings (like changing output power and SoC limits) are still performed via the App APIs, as these functionalities are not supported by the Web APIs. Therefore, if your IP is currently blocked, this update will not enable parameter changes until your IP block is lifted.
> 
> In summary, this update offers a workaround for data retrieval in the face of IP blocks, but parameter settings remain dependent on the App APIs and will only function when your IP is not blocked.

# noah-mqtt
![License](https://img.shields.io/github/license/mtrossbach/noah-mqtt) ![GitHub last commit](https://img.shields.io/github/last-commit/mtrossbach/noah-mqtt) ![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/mtrossbach/noah-mqtt)

`noah-mqtt` is a standalone application designed to retrieve data and metrics from your Growatt NOAH 2000 home battery used in balcony power plants. It publishes this information to an MQTT broker, making it easily accessible for Home Assistant or other applications.

The application features Home Assistant auto-discovery, allowing your NOAH devices to be automatically recognized and integrated with Home Assistant via the MQTT integration.

# ![HomeAssistant screenshot](/assets/ha-screenshot.png)

🌟 If you find my project helpful, please consider giving me a star on GitHub! Your support motivates me to improve and delve deeper into enhancing the project. Thank you!

---

# Configuration

`noah-mqtt` supports three API modes:

*   **`app`**: (previous default) This mode utilizes the Shine App APIs.  These APIs offer faster data updates and support setting parameters. However, they are the least stable, as they are prone to change with new app updates.  They are also subject to strict rate limits, which may result in IP bans.
*   **`web`**: This mode uses the Growatt Website APIs. These APIs provide a more stable way to fetch data.  Setting parameters is not supported in this mode.
*   **`web+app`**: (current default) This mode combines the best of both worlds. It uses the Growatt Website APIs for data fetching (for stability) and the App APIs for setting parameters.


You can configure `noah-mqtt` using the following environment variables:

| Environment Variable               | Description                                                                             | Default                        |
|:-----------------------------------|:----------------------------------------------------------------------------------------|:-------------------------------| 
| `LOG_LEVEL`                        | Sets the logging level of the application                                               | INFO                           |
| `POLLING_INTERVAL`                 | Time in seconds between fetching new status data                                        | 30                             |
| `BATTERY_DETAILS_POLLING_INTERVAL` | Time in seconds between fetching battery details (per battery SoC & temperature).       | 180                            |
| `PARAMETER_POLLING_INTERVAL`       | Time in seconds between fetching parameter data (system-output-power, charging limits). | 180                            |
| `GROWATT_API_MODE`                 | Growatt API mode, either `app`, `web`, `web+app`                                        | web+app                        |
| `GROWATT_USERNAME`                 | Your Growatt account username (required)                                                | -                              |
| `GROWATT_PASSWORD`                 | Your Growatt account password (required)                                                | -                              |
| `GROWATT_SERVER_URL_WEB`           | Growatt server url for web apis                                                         | https://openapi.growatt.com    |
| `GROWATT_SERVER_URL_APP`           | Growatt server url for app apis                                                         | https://server-api.growatt.com |
| `GROWATT_HTTP_TIMEOUT`             | Timeout in seconds for a single request to the Growatt servers                          | 30                             |
| `GROWATT_RETRY_ATTEMPTS`           | Total attempts per Growatt request on errors like `EOF` or timeouts (1 = no retry)      | 4                              |
| `GROWATT_RETRY_DELAY`              | Seconds before the first retry; doubles with every further retry (max. 120 s)           | 5                              |
| `MQTT_HOST`                        | Address of your MQTT broker (required)                                                  | -                              |
| `MQTT_PORT`                        | Port number of your MQTT broker                                                         | 1883                           |
| `MQTT_CLIENT_ID`                   | Identifier for the MQTT client                                                          | noah-mqtt                      |
| `MQTT_USERNAME`                    | Username for connecting to your MQTT broker                                             | -                              |
| `MQTT_PASSWORD`                    | Password for connecting to your MQTT broker                                             | -                              |
| `MQTT_TOPIC_PREFIX`                | Prefix for MQTT topics used by Noah-mqtt                                                | noah2mqtt                      |
| `HOMEASSISTANT_TOPIC_PREFIX`       | Prefix for topics used by Home Assistant                                                | homeassistant                  |

Adjust these settings to fit your environment and requirements.

---

# Data provided by noah-mqtt

## Published Topics

The following MQTT topics are used by `noah-mqtt` to publish data:

### 1. General Device Data
- **Topic:** `noah2mqtt/{DEVICE_SERIAL}`
- **Description:** This topic contains general data about the device.
- **Example:** `noah2mqtt/0ABC00AA15AA00AA`
- **Example Payload:**
```json
{
  "output_w": 398, // current output power in watts
  "solar_w": 102, // current solar generation power in watts
  "soc": 40, // current state of charge of the whole appliance
  "charge_w": 0, // current charging power in watts
  "discharge_w": 314, // current discharge power in watts
  "battery_num": 2, // number of batteries
  "generation_total_kwh": 319.8, // total energy generation
  "generation_today_kwh": 3.1, // engery generation today
  "work_mode": "load_first", // current work mode: load_first or battery_first
  "status": "online" // connectivity status: online or offline
}
```

### 2. Battery Information
- **Topic:** `noah2mqtt/{DEVICE_SERIAL}/BAT{BAT_NR}`
- **Description:** This topic contains information about the device's batteries. Replace `{BAT_NR}` with the battery number (e.g., BAT0, BAT1, BAT2, etc.).
- **Example:** `noah2mqtt/0ABC00AA15AA00AA/BAT0`
- **Example Payload:**
```json
{
   "serial": "0ABC00AA15AA00AA", // battery serial number
   "soc": 42, // current state of charge of this battery
   "temp": 26 // current temperatur of this battery
}
```

### 3. Device Configuration
- **Topic:** `noah2mqtt/{DEVICE_SERIAL}/parameters`
- **Description:** This topic contains the current configuration parameters of the device.
- **Example:** `noah2mqtt/0ABC00AA15AA00AA/parameters`
- **Example Payload:**
```json
{
   "charging_limit": 100, // battery charging limit in percent, between 70 and 100
   "discharge_limit": 9, // battery discharge limit in percent, between 0 and 30
   "output_power_w": 800 // system output power in watts, between 0 and 800 
}
```

## Setting Device Parameters

You can update the device's parameter settings by posting a message to the following topic:

- **Topic:** `noah2mqtt/{DEVICE_SERIAL}/parameters/set`
- **Description:** Send configuration settings to this topic to update the device's parameters.
- **Example:** `noah2mqtt/1234567890/parameters/set`
- **Example Payload:**
```json
{
   "charging_limit": 100, // battery charging limit in percent, between 70 and 100
   "discharge_limit": 9, // battery discharge limit in percent, between 0 and 30
   "output_power_w": 800 // system output power in watts, between 0 and 800 
}
```


---

# Running the application

## Option 1: Running `noah-mqtt` with Docker

To run the latest version of `noah-mqtt` using Docker, follow these steps:

1. **Install Docker**: Ensure Docker is installed on your system. You can download Docker Desktop from [Docker’s official website](https://www.docker.com/products/docker-desktop).

2. **Open a Terminal**:
   - **Windows**: Use Command Prompt or PowerShell.
   - **Linux/macOS**: Use the Terminal.

3. **Execute the Docker Command**: Run the following command, replacing the placeholders with your actual values:

   ```
   docker run -d --name noah-mqtt --restart unless-stopped -e GROWATT_USERNAME=myusername -e GROWATT_PASSWORD=mypassword -e MQTT_HOST=localhost -e MQTT_PORT=1883 ghcr.io/dominikvogel/noah-mqtt:latest
   ```
   
- Replace myusername with your Growatt username.
- Replace mypassword with your Growatt password.
- Replace localhost with the hostname or IP address of your MQTT broker.
- Replace 1883 with the port number your MQTT broker uses (default is 1883).

The application will connect to your MQTT broker and retrieve all metrics and data for your NOAH devices. `--restart unless-stopped` makes Docker restart the container automatically if it ever exits (e.g. after a lost MQTT connection) and after a reboot of the host.

> [!NOTE]
> `localhost` inside a container refers to the container itself. If your MQTT broker runs on the same host, use the host's IP address instead.

## Option 2: Running `noah-mqtt` with Docker Compose

Docker Compose is the recommended way to run `noah-mqtt` permanently, e.g. on a home server. The repository contains a ready-to-use [`docker-compose.yml`](docker-compose.yml) and an [`.env.example`](.env.example) template for your credentials.

1. **Install Docker with the Compose plugin**: See [Docker’s installation guide](https://docs.docker.com/compose/install/). Check with `docker compose version`.

2. **Create a directory and get the files**:

   ```bash
   mkdir noah-mqtt && cd noah-mqtt
   curl -LO https://raw.githubusercontent.com/DominikVogel/noah-mqtt/main/docker-compose.yml
   curl -L -o .env https://raw.githubusercontent.com/DominikVogel/noah-mqtt/main/.env.example
   ```

3. **Enter your settings**: Open `.env` and fill in at least `GROWATT_USERNAME`, `GROWATT_PASSWORD` and `MQTT_HOST`. All variables from the [Configuration](#configuration) table can be set there. Keep this file private, it contains your passwords.

4. **Start the container**:

   ```bash
   docker compose up -d
   ```

5. **Check the logs**:

   ```bash
   docker compose logs -f
   ```

The `docker-compose.yml` looks like this:

```yaml
services:
  noah-mqtt:
    image: ghcr.io/dominikvogel/noah-mqtt:latest
    # build: .
    container_name: noah-mqtt
    restart: unless-stopped
    env_file: .env
    environment:
      TZ: Europe/Berlin
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
```

- `restart: unless-stopped` restarts the container automatically if it exits and after a reboot of the host.
- `TZ` sets the time zone used in the logs. Adjust it if you are not in Germany.
- The logging options limit the log files to 3 × 10 MB.

**Updating** to the latest image:

```bash
docker compose pull && docker compose up -d
```

The image is rebuilt automatically on the 1st of every month (and on every push to `main`) so that it contains the latest Go security patches. Run the update command above regularly, e.g. once a month, to get them on your server. Tools like [Watchtower](https://containrrr.dev/watchtower/) can do this automatically.

Each build first runs the tests and [`govulncheck`](https://go.dev/doc/tutorial/govulncheck), the official Go vulnerability scanner. If it finds a known vulnerability that the code actually reaches, the workflow fails and the previous image stays in place. In that case, update the affected dependency (Dependabot usually opens a pull request for it) and push again.

> [!NOTE]
> GitHub disables scheduled workflows after 60 days without activity in the repository. If that happens, re-enable the `docker-image` workflow in the repository's **Actions** tab.

**Building the image yourself** instead of pulling it: clone the repository, replace the `image:` line with `build: .` in `docker-compose.yml` and run `docker compose up -d --build`.

## Option 3: Compiling and running the binary yourself

To compile the binary yourself, ensure you have Go installed on your machine:

1. **Install Go**: Download and install Go 1.26 or newer from [the official Go website](https://golang.org/dl/).

2. **Clone the Repository**: Open a terminal and run the following command to clone the repository:
        
        git clone https://github.com/DominikVogel/noah-mqtt.git
        cd noah-mqtt

3. **Build the application**:

        go build -o noah-mqtt ./cmd/noah-mqtt

   On Windows, use `go build -o noah-mqtt.exe ./cmd/noah-mqtt` instead.

4. **Run the Application**: Open a terminal in the directory containing the binary and run it using the appropriate command for your OS, setting the necessary environment variables:

   - **Windows** (Command Prompt):

     ```sh
     set GROWATT_USERNAME=myusername
     set GROWATT_PASSWORD=mypassword
     set MQTT_HOST=localhost
     set MQTT_PORT=1883
     noah-mqtt.exe
     ```

   - **Windows** (PowerShell):

     ```sh
     $env:GROWATT_USERNAME=„myusername“
     $env:GROWATT_PASSWORD=„mypassword“
     $env:MQTT_HOST=„localhost“
     $env:MQTT_PORT=„1883“
     .\noah-mqtt.exe
     ```

   - **Linux/macOS**:

     ```sh
     GROWATT_USERNAME=myusername GROWATT_PASSWORD=mypassword MQTT_HOST=localhost MQTT_PORT=1883 ./noah-mqtt
     ```

Again, replace `myusername`, `mypassword`, `localhost`, and `1883` with your actual Growatt account details and MQTT broker information.

---

# Integration into HomeAssistant

`noah-mqtt` interacts with Home Assistant by publishing data from your Growatt NOAH 2000 home battery to an MQTT broker. This setup allows Home Assistant to subscribe to and integrate this data seamlessly into its ecosystem.

![Home Assistant Integration](./assets/noah-mqtt-ha-dark.drawio.png#gh-dark-mode-only)
![Home Assistant Integration](./assets/noah-mqtt-ha.drawio.png#gh-light-mode-only)

If you’re already using MQTT with other integrations like zigbee2mqtt or AhoyDTU, you already have the MQTT integration configured and active. In this case, you can skip step 1 and 2 as your existing setup should work with `noah-mqtt`.

The following integration process for `noah-mqtt` with Home Assistant works for all installation methods, regardless of how Home Assistant is installed—whether it’s through Home Assistant OS, Home Assistant Supervised, or Home Assistant Container. 

1. **Set Up an MQTT Broker**:  
   Ensure you have an MQTT broker running, such as [Mosquitto](https://mosquitto.org/), and that it’s accessible from both Noah-mqtt and Home Assistant.

2. **Check MQTT Integration in Home Assistant**:  
   - Navigate to **Settings** > **Devices & Services** in Home Assistant.
   - Click **Add Integration** and select „MQTT“.
   - Enter your MQTT broker details (hostname, port, username, password).
   - Test the connection to ensure it’s working correctly.

3. **Run noah-mqtt**:  
   Start `noah-mqtt` using the appropriate configuration for your MQTT broker.

4. **Verify Device Discovery**:  
   Check **Devices** and **Entities** under **Settings** > **Devices & Services** in Home Assistant to confirm that your Noah devices are automatically discovered.

By following these steps, `noah-mqtt` will communicate with Home Assistant via your MQTT broker, also supporting automatic device discovery. If you already have MQTT set up, it should integrate seamlessly with your existing configuration.

