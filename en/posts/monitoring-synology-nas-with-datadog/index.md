<!--
tags: [ "observability", "synology", "datadog" ]
date_created: "2026-08-16T15:59:44+02:00"
article: true
date: "2026-08-16T15:59:44+02:00"
date_precision: instant
summary: "A step-by-step setup for monitoring Synology NAS hardware and services with Datadog through SNMP and a containerized Agent, including alerts and troubleshooting."
language: en
-->

<h1 class="p-name">Monitoring a Synology NAS with Datadog</h1>

There are two things worth watching on a NAS: the hardware (disks, RAID, temperature) and everything running on top of it. Datadog covers the first over SNMP and the second with its Agent, so I run both out of a single container on the NAS itself.

Here's the whole setup, in the order I'd do it again.

## Step 1: Enable SNMP on DSM

1. Open DSM > Control Panel > Terminal & SNMP > SNMP.
2. Check "Enable SNMP service".
3. Enable SNMPv3 and create a user. On my NAS, DSM supports SHA-1 for authentication and AES-128 for privacy, so I selected SHA and AES. Check which options your version of DSM supports.
4. Write down your NAS's LAN IP. You need that one, not `127.0.0.1`, because the Agent runs in a bridged container.

## Step 2: Open the firewall for SNMP

Under Control Panel > Security > Firewall, allow UDP port 161 from the Agent. Mine runs on the NAS itself, but its traffic comes from a Docker bridge. Check the source subnet on your system rather than assuming it’s the default (`172.17.0.0/16`). Limit the rule to the sources that need access.

## Step 3: Install Container Manager

Open Package Center and install Container Manager, which is what Docker got renamed to in DSM 7.2. Launch it once so it initializes before you create anything.

## Step 4: Get a Datadog API key

In Datadog, go to Organization Settings > API Keys and create a key for the Agent. The examples below use placeholders. Keep the real API key and SNMP credentials out of version control, restrict access to both files and redact them before sharing configurations or screenshots.

## Step 5: Create the SNMP config, then the compose project

Order matters here. Create the SNMP config file before the container exists. If the path isn't there when Docker starts the container, Docker creates an empty directory in its place and your config gets silently ignored.

1. In File Station, create a project folder called `datadog-agent` in the `docker` shared folder. Mine is at `/volume1/docker/datadog-agent`. Inside the project folder, create a `conf.d` subfolder.
2. Inside `conf.d`, create `snmp.yaml` with your NAS IP and the SNMPv3 credentials from step 1:

<pre class="code-scroll" tabindex="0" role="group" aria-label="SNMP configuration: snmp.yaml"><code>init_config:
  loader: core
  use_device_id_as_hostname: true

instances:
  - ip_address: '192.168.1.XXX'      # your NAS LAN IP from step 1
    snmp_version: 3
    profile: synology-disk-station    # pins Datadog's official Synology profile
    user: 'synology-monitor'
    authProtocol: 'SHA'
    authKey: 'your-authentication-key'
    privProtocol: 'AES'
    privKey: 'your-privacy-key'
    tags:
      - device_type:synology_nas
      - environment:prod</code></pre>

3. Save it, then go to Project > Create in Container Manager.
4. Name the project, e.g. `datadog-agent`.
5. For Path, pick the project folder you just created. DSM keeps the Compose file and project data there.
6. Under Source, choose "Create docker-compose.yml".
7. Paste the following configuration. It includes the `snmp.yaml` bind mount under `volumes:`.

<pre class="code-scroll" tabindex="0" role="group" aria-label="Datadog Agent: docker-compose.yml"><code>services:
  datadog-agent:
    image: datadog/agent:7
    container_name: datadog-agent
    restart: unless-stopped
    network_mode: bridge          # avoids a port conflict on my NAS
    cgroup: host                  # compose equivalent of `docker run --cgroupns host`
    environment:
      DD_API_KEY: "your-datadog-api-key"
      DD_SITE: "datadoghq.com"
      DD_ENV: "prod"
      DD_HOSTNAME: "synology-nas"
      DD_APM_ENABLED: "false"
      DD_PROCESS_AGENT_ENABLED: "true"
      DD_LOGS_ENABLED: "true"
      DD_LOGS_CONFIG_CONTAINER_COLLECT_ALL: "true"
      DD_CHECK_RUNNERS: "2"       # lower to 1 on Atom/Celeron models
      # Leave DD_SYSTEM_PROBE_ENABLED alone. My NAS's 4.4 kernel lacks the eBPF support it needs.
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - /proc/:/host/proc/:ro
      - /sys/fs/cgroup/:/host/sys/fs/cgroup:ro   # goes with cgroup: host above, for correct container and process metrics
      - /volume1/docker/datadog-agent/conf.d/snmp.yaml:/etc/datadog-agent/conf.d/snmp.d/conf.yaml:ro
    labels:
      com.datadoghq.ad.check_names: '["snmp"]'</code></pre>

Before deploying, adjust the last volume path and set `DD_SITE` for your Datadog region. This setup gives the Agent access to the Docker socket. The `:ro` mount doesn’t make the Docker API read-only, so only grant that access to a container you trust.

I collect logs from all containers. That’s optional: it can send sensitive information to Datadog and increase ingestion costs. If you only want metrics, set `DD_LOGS_ENABLED` and `DD_LOGS_CONFIG_CONTAINER_COLLECT_ALL` to `"false"`.

8. Click Next, look over the settings and deploy. Container Manager pulls `datadog/agent:7` and starts it with the SNMP config already mounted, so there's nothing left to edit afterwards.

## Step 6: Check that it came up

Open a terminal from Container Manager, or SSH into DSM and run `docker exec -it datadog-agent bash`, then:

```
agent status
```

Look for the SNMP and process checks, and the Logs Agent if you enabled it. Make sure the container stays up. To inspect the SNMP check, run:

<pre class="code-scroll" tabindex="0" role="group" aria-label="Check SNMP status"><code>agent status | grep -A 10 snmp</code></pre>

I look for the `vendor:synology` tag and check that the Agent loaded the `synology-disk-station` profile. That gives me disk, RAID, SMART and temperature data without writing an OID list by hand.

Then open Infrastructure > Devices in Datadog. The NAS shows up there with its model, serial number and DSM version as metadata.

## Step 7: Confirm metrics are flowing

These are the names I confirmed in my setup. In Metrics Explorer, search for:

- `snmp.synology.diskTemperature`
- `snmp.synology.diskStatus`
- `snmp.synology.raidStatus`
- `snmp.synology.system.temperature`
- `system.cpu.*` and `system.mem.*`, which come from the host check rather than SNMP

Give it about five minutes. If you can see temperatures but not the two status metrics, check the profile your Agent loaded. Datadog’s [Synology profile](https://github.com/DataDog/integrations-core/blob/812abb9be7a8603d5db45ae643022850b04d71c6/snmp/datadog_checks/snmp/data/default_profiles/synology-disk-station.yaml) maps disk and RAID states to the `synology_disk_status` and `synology_raid_status` tags. If that’s what you see, filter by those tags instead of comparing a metric to a status code. If nothing turns up, skip to the troubleshooting list at the end.

## Step 8: Alerts

Monitors > New Monitor > Metric, then set up these:

- `snmp.synology.system.temperature` above 60°C, critical.
- `snmp.synology.system.temperature` above 50°C, warning.
- `snmp.synology.diskTemperature` above 50°C on any disk, warning.
- `snmp.synology.diskStatus` anything other than 1 (normal), critical.
- `snmp.synology.raidStatus` showing `degrade` or `crashed`, critical.
- Volume usage above 90%, critical.
- Volume usage above 80%, warning.

For volume usage, calculate `100 × (1 − free bytes / total bytes)` for the same volume at the same time. A 10 TB volume with 1 TB free is 90% used, not 10%. Check how your Agent reports `raidFreeSize` and `raidTotalSize` before using them: the linked profile declares both as monotonic counts. Don’t divide rates or changes in those counters. Use current capacity readings with a nonzero total, or a percentage-used metric you’ve checked against DSM.

The temperature thresholds are a starting point. Check what your drives are rated for and adjust them accordingly.

## Step 9: A dashboard

Dashboards > New Dashboard, then:

- Color-coded query-value widgets for disk status, RAID status and current temperature. These are the ones you actually glance at.
- Timeseries for CPU, memory, network throughput and storage I/O.
- A table grouped by `synology_disk_id` or `synology_raid_name` for the per-disk and per-volume breakdown.

I keep the NDM device page for the NAS pinned next to it, since that's where the topology and metadata live.

## Maintenance

DSM updates have a habit of resetting SNMP settings, so after each one check that the service is still enabled, the credentials still match and the Docker bridge subnet is still in the allowed sources. After a Container Manager update, run `agent status` once to confirm the container came back cleanly, since network defaults sometimes shift.

## When something breaks

The container keeps restarting or reports certificate errors: on my NAS, host networking caused a port conflict with DSM. If you’re using host networking, check the logs for that conflict and try `network_mode: bridge`.

No SNMP data at all: check that `ip_address` is the NAS’s LAN IP, not localhost. Confirm the firewall allows UDP 161 from the bridge subnet and that the SNMP version, credentials and protocols match DSM. I use SHA and AES.

`snmp.yaml` mounted as a directory instead of a file: the file didn't exist yet when the container was first created. Delete the directory Docker made, create the real file in File Station, redeploy the project.

The Agent eating CPU: drop `DD_CHECK_RUNNERS` to 1.

No fan or power status: that one's expected. Those scalar OIDs ship disabled in Datadog's profile. Add them to the SNMP config by hand if you want them.
