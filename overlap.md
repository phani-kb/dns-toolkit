# DNS Toolkit - Detailed Overlap Analysis

This document provides comprehensive overlap analysis between different DNS sources, showing how entries are shared across blocklists and allowlists.

**Last Updated:** 2026-12-26 02:08:25 UTC

## How to read this analysis

- Unique Entries (same list type): number of entries found only in this source when compared with other sources of the same list type (blocklist vs. blocklist, allowlist vs. allowlist). If this is `0` the source is fully covered by other sources of the same list type.
- Conflicts (cross-list overlaps): entries from this source that also appear in sources of a different list type (for example an entry present in a blocklist and an allowlist). Conflicts may indicate data mismatches.
- Overlap % (in the table): shown relative to the target source (overlap_count / target_total_count). High values mean the target is largely covered by this source.
- High overlap with low Unique: the source is mostly redundant and can be deprioritized or disabled.
- Low overlap with high Unique: the source contributes unique entries and may be valuable to keep.

## Overview

| Metric | Value |
|--------|-------|
| Total Sources Analyzed | 163 |
| Total Entries Analyzed | 10.7M |

**Sources by List Type:**

| List Type | Count |
|-----------|-------|
| allowlist | 22 |
| blocklist | 141 |

**Sources by Type:**

| Source Type | Count |
|-------------|-------|
| adguard | 34 |
| cidr_ipv4 | 3 |
| domain | 87 |
| ipv4 | 39 |

## Detailed Source Analysis

### 1Hosts (Lite)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 203.0K | Targets: 70 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 4.9K | 74.6% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 241 | 68.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 67.8% |
| YousList | blocklist | hostname | 625 | 419 | 67.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 11.3K | 60.8% |
| WaLLy3K | blocklist | domain | 350 | 171 | 48.9% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 315 | 44.6% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 165 | 44.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 29.9K | 42.9% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 586 | 36.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 34 | 35.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 138 | 34.6% |
| hufilter | blocklist | hostname | 92 | 31 | 33.7% |
| hkamran80_smarttv | blocklist | domain | 294 | 96 | 32.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 109 | 29.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.1K | 25.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3.7K | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 29 | 23.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 49.8K | 20.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.6K | 20.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 36.7K | 17.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 36.5K | 16.8% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.5K | 16.7% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 10.8K | 14.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.6K | 13.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 13.2K | 13.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 4.4K | 11.7% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 3.6K | 2.9% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 142 | 2.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 16 | 2.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 77 | 2.0% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 20 | 1.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 220 | 1.2% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 3.3K | 1.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 669 | 0.9% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 563 | 0.9% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 26 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 18 | 0.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 67 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 124 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 461 | 0.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 2 | 0.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 49 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 21 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 16 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 723 | 0.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 11 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 33 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 459 | 0.2% |
| kadantiscam | blocklist | domain | 53.4K | 83 | 0.2% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 427 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.1K | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 211 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 626 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 743 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 67 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 110 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |

</details>

---

### abpvn_hosts

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.0K | Targets: 8 | Unique: 948 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| EasyList | blocklist | adguard | 70.9K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 22 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 28 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 21 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.3K | 2 | 0.0% |

</details>

---

### Adaway

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.5K | Targets: 49 | Unique: 0 | Conflicts: 35</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| YousList | blocklist | hostname | 625 | 111 | 17.8% |
| WaLLy3K | blocklist | domain | 350 | 54 | 15.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.7K | 14.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.4K | 8.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 269 | 7.5% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 6.5K | 6.4% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 6 | 6.2% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 17 | 4.5% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 408 | 3.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 433 | 2.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 10 | 2.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.9K | 2.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 11 | 1.5% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 520 | 1.4% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 10 | 1.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 409 | 1.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 690 | 1.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.1K | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.8K | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 25 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 89 | 0.6% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1.0K | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 5 | 0.3% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 14 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 2 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 50 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 24 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 28 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 25 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |

</details>

---

### AdBlockID

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 92 | Targets: 8 | Unique: 33 | Conflicts: 58</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 216 | 1 | 0.5% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 3 | 0.2% |
| EasyList | blocklist | adguard | 70.9K | 5 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 9 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 4 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 35 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.3K | 1 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 69.7K | 537 | 0.8% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 702 | 0.3% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 537 | 0.2% |
| EasyList | blocklist | adguard | 70.9K | 136 | 0.2% |
| Easy Privacy | blocklist | adguard | 56.3K | 44 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 9 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 35 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 3 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 42 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 1 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 8 | 0.0% |

</details>

---

### AdGuard Base filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 707 | Targets: 28 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 537 | 0.8% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 161 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 13 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 683 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 59 | 0.3% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 315 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 41 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 558 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 537 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 35 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 33 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 7 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 5 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 42 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 5 | 0.0% |

</details>

---

### AdGuard CNAME Mail Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 405.8K | Targets: 14 | Unique: 405.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 427 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 9 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 4 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 5 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |

</details>

---

### AdGuard CNAME Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 298.2K | Targets: 22 | Unique: 176.2K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 106.4K | 51.2% |
| hufilter | blocklist | hostname | 92 | 16 | 17.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2.3K | 15.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 584 | 3.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 5.3K | 2.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.3K | 1.6% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1.1K | 1.6% |
| Adaway | blocklist | hostname | 6.5K | 50 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 809 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 29 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1.3K | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 76 | 0.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 206 | 0.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 2 | 0.5% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 360 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 43 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 60 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 208.5K | Targets: 25 | Unique: 0 | Conflicts: 205</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardSDNSFilter_exceptions | allowlist | adguard | 208 | 204 | 98.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.4% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 63.2K | 90.7% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 1.2K | 87.1% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.1% |
| EasyList | blocklist | adguard | 70.9K | 51.2K | 72.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 702 | 52.7% |
| Easy Privacy | blocklist | adguard | 56.3K | 28.8K | 51.1% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 68.4K | 31.4% |
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 53 | 14.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 2.4K | 6.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 4.2K | 3.3% |
| abpvn_hosts | blocklist | adguard | 1.0K | 22 | 2.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 30 | 2.0% |
| AdBlockID | allowlist | adguard | 92 | 1 | 1.1% |
| AdBlockID | blocklist | adguard | 3.8K | 35 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 119 | 0.7% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 39 | 0.5% |
| CJX Annoyance | blocklist | adguard | 1.8K | 9 | 0.5% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 10 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 2 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 227 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 12 | 0.0% |

</details>

---

### AdGuard DNS filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 207.7K | Targets: 68 | Unique: 0 | Conflicts: 39</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | domain_adguard | 707 | 683 | 96.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.5K | 93.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 63.2K | 90.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 296 | 84.1% |
| hufilter | blocklist | hostname | 92 | 70 | 76.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.2% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 106.4K | 35.7% |
| HaGeZi Pro | blocklist | domain | 240.7K | 85.2K | 35.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 68.4K | 31.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5.0K | 26.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.1K | 25.3% |
| YousList | blocklist | hostname | 625 | 152 | 24.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 28 | 22.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 36.7K | 18.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 17 | 17.5% |
| Adaway | blocklist | hostname | 6.5K | 1.0K | 15.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.1K | 13.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.2K | 11.8% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.8K | 11.8% |
| WaLLy3K | blocklist | domain | 350 | 36 | 10.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 24 | 6.6% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2.4K | 6.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 21 | 5.6% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 20 | 5.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 5.0K | 4.9% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.2K | 4.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 553 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 4.2K | 3.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 36 | 0.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 36 | 0.9% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 10 | 0.7% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 119 | 0.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 45 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 272 | 0.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 339 | 0.4% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 182 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 11 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 7 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 29 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 261 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 203 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 3 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 103 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 7 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 19 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 258 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 542 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 12 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 339 | 0.0% |

</details>

---

### AdGuard Spyware Filter - Mobile

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.3K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 5 | 1.4% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 806 | 1.2% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 1.2K | 0.6% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 802 | 0.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 71 | 0.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.3K | 79 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 3 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 2 | 0.0% |

</details>

---

### AdGuardSDNSFilter_exceptions

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 208 | Targets: 1 | Unique: 4 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard DNS filter | allowlist | adguard | 216 | 204 | 94.4% |

</details>

---

### AdGuardTeam_HttpsExclusions_android

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 97 | Targets: 10 | Unique: 71 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_banks

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 4.0K | Targets: 10 | Unique: 4.0K | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 9 | 0.5% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 10 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_firefox

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 18 | Targets: 3 | Unique: 14 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_issues

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 67 | Targets: 6 | Unique: 58 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_mac

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 11 | Targets: 2 | Unique: 6 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |

</details>

---

### AdGuardTeam_HttpsExclusions_sensitive

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 182 | Targets: 12 | Unique: 155 | Conflicts: 15</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 3 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 11 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### AdGuardTeam_HttpsExclusions_windows

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 9 | Targets: 3 | Unique: 6 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |

</details>

---

### AntiAdBlockFilters

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.8K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 91.5% |
| Easy Privacy | blocklist | adguard | 56.3K | 2.0K | 3.6% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 2.0K | 1.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 2.0K | 0.9% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 59 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 25 | 0.1% |
| EasyList | blocklist | adguard | 70.9K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 2 | 0.0% |

</details>

---

### bigdargon_hostsVN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.6K | Targets: 56 | Unique: 0 | Conflicts: 49</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.0K | 56.2% |
| Adaway | blocklist | hostname | 6.5K | 2.7K | 41.5% |
| YousList | blocklist | hostname | 625 | 198 | 31.7% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 90 | 24.1% |
| WaLLy3K | blocklist | domain | 350 | 83 | 23.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 76 | 21.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 204 | 12.6% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 12 | 12.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 13 | 10.4% |
| hkamran80_smarttv | blocklist | domain | 294 | 30 | 10.2% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 59 | 8.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 6.2K | 8.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1.1K | 8.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 7.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 7.6K | 7.5% |
| tranco | allowlist | domain_top | 500 | 35 | 7.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 4.6K | 6.6% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 21 | 5.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11.3K | 5.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 21 | 5.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.5K | 4.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 6.3K | 2.9% |
| HaGeZi Pro | blocklist | domain | 240.7K | 6.9K | 2.9% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 5.0K | 2.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 524 | 1.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 14 | 1.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 42 | 1.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 478 | 0.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 56 | 0.4% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 141 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 157 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 4 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 52 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 18 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 8 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 12 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 98 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 25 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 27 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 43 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 10 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 6 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 125 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 14 | 0.0% |

</details>

---

### BinaryDefense_Banlist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 4.1K | Targets: 24 | Unique: 0 | Conflicts: 15</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 657 | 12.8% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 29 | 9.9% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 827 | 8.1% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 2.4K | 6.4% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 1.3K | 6.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 905 | 6.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 944 | 5.2% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 734 | 5.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 87 | 4.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 85 | 4.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 76 | 4.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 496 | 2.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 2.9K | 2.7% |
| Greensnow | blocklist | ipv4 | 1.9K | 48 | 2.5% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 213 | 1.2% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 2 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 46 | 0.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 2 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 1 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 15 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 24 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 15 | 0.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 35 | 0.0% |

</details>

---

### BlockListDE_Brute

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 869 | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4 | 18.2K | 713 | 3.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 54 | 2.8% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 313 | 1.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 12 | 1.2% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 9 | 0.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 48 | 0.5% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 99 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 46 | 0.3% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 1 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 218 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 13 | 0.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 16 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 27 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 10 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 13 | 0.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 2 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 8 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 2 | 0.0% |

</details>

---

### BlockListDE_Strong

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 293 | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 105 | 5.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 104 | 5.5% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 104 | 5.5% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 59 | 2.3% |
| Greensnow | blocklist | ipv4 | 1.9K | 35 | 1.8% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 241 | 1.3% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 101 | 0.7% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 29 | 0.7% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 229 | 0.6% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 48 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 263 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 29 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 1 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 14 | 0.1% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 1 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 9 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 8 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 6 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 3 | 0.0% |

</details>

---

### Blocklists UT1 Cryptojacking

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.5K | Targets: 38 | Unique: 10.0K | Conflicts: 5</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 3 | 2.4% |
| WaLLy3K | blocklist | domain | 350 | 4 | 1.1% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 24 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 4 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 145 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 21 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 204 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 204 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 33 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 74 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 4 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 49 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 36 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 17 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 67 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 40 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 128 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 17 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 45 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 8 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 265 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 34 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 2 | 0.0% |

</details>

---

### Blocklists UT1 Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 240.0K | Targets: 48 | Unique: 14.9K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17.6K | 97.2% |
| phishing_army | blocklist | domain | 147.8K | 63.6K | 43.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.1K | 42.6% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 222 | 41.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 33.0K | 26.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 42.3K | 19.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 992 | 7.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 3.3K | 3.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 576 | 2.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 10.8K | 2.3% |
| HaGeZi Pro | blocklist | domain | 240.7K | 4.7K | 1.9% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 17.1K | 1.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 19.5K | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1.3K | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 176 | 1.2% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 6.3K | 1.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 274 | 0.7% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| kadantiscam | blocklist | domain | 53.4K | 209 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 114 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 49 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 3 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 15 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 12 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 211 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 11 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 40 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 25 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 141 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 103 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 24 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 14 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 7 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 7 | 0.0% |

</details>

---

### Blocklists UT1 Shortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 4.6K | Targets: 34 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 4.1K | 68.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 175 | 35.1% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 61 | 14.6% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 5 | 0.7% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 8 | 0.5% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 68 | 0.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 21 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 94 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 15 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 5 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 11 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 7 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 17 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 87 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 15 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 23 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 24 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 76 | 0.0% |

</details>

---

### Borestad_AbuseIPDB_S100_3d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 106.8K | Targets: 32 | Unique: 24.1K | Conflicts: 43</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 293 | 263 | 89.8% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.6K | 83.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1.6K | 83.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 2.9K | 70.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 6.7K | 65.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 856 | 65.3% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 9.3K | 64.1% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 9.6K | 63.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 3.0K | 58.9% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 983 | 52.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 812 | 42.8% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 7.0K | 41.5% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 15.3K | 41.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 8.3K | 40.1% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 7.1K | 39.2% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 6 | 30.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 5.3K | 29.3% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 218 | 25.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 178 | 18.3% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 20 | 11.6% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 129 | 5.0% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 14 | 3.5% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 510 | 2.6% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 427 | 2.3% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 8 | 1.6% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 30 | 1.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 43 | 0.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 43 | 0.4% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 524 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 6 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 5 | 0.1% |

</details>

---

### Boutetnico_URL_Shorteners

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 418 | Targets: 22 | Unique: 208 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Korlabs_UrlShortener | blocklist | domain | 499 | 65 | 13.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 61 | 1.3% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 6 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 16 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 12 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 10 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 4 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 2 | 0.0% |

</details>

---

### BruteforceBlocker

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 22 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1.8K | 97.5% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 105 | 35.8% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1.9K | 12.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 153 | 8.1% |
| Greensnow | blocklist | ipv4 | 1.9K | 111 | 5.8% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 962 | 5.3% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 1.1K | 3.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 59 | 2.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 87 | 2.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1.6K | 1.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 199 | 1.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 63 | 0.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 81 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 36 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 12 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 6 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 22 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 6 | 0.0% |

</details>

---

### CF_Torrent_Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 118 | Targets: 5 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 84 | 84 | 100.0% |
| Torrent Trackers | blocklist | domain | 519 | 106 | 20.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |

</details>

---

### CINSScore_BadGuys_Army

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 15.0K | Targets: 21 | Unique: 0 | Conflicts: 17</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 14.5K | 9.8K | 67.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 905 | 22.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 3.3K | 19.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 3.0K | 14.4% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 4.4K | 11.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1.1K | 10.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 9.6K | 9.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 322 | 6.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 793 | 4.4% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 81 | 4.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 78 | 4.1% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 16 | 1.8% |
| Greensnow | blocklist | ipv4 | 1.9K | 31 | 1.6% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 246 | 1.4% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 26 | 1.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 48 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 1 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 17 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 25 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 17 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 27 | 0.0% |

</details>

---

### CJX Annoyance

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.8K | Targets: 7 | Unique: 1.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 9 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.3K | 4 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 55 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 3 | 0.0% |

</details>

---

### cyberhost_malware-blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 109.6K | Targets: 47 | Unique: 18.7K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 266 | 49.8% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 3.5K | 14.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 32.4K | 5.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 5 | 4.0% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 6 | 2.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 2.5K | 2.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 24.2K | 1.6% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 80 | 1.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3.3K | 1.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 535 | 1.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 17.6K | 1.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 170 | 1.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 139 | 1.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1.9K | 0.9% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 140 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 168 | 0.6% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| phishing_army | blocklist | domain | 147.8K | 714 | 0.5% |
| HaGeZi Pro | blocklist | domain | 240.7K | 948 | 0.4% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 2 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 271 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 36 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 167 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 18 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 461 | 0.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 632 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 11 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 42 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 182 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 27 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 5 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 308 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 19 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 72 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 26 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 5 | 0.0% |

</details>

---

### Dan Pollock's List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 13.1K | Targets: 55 | Unique: 0 | Conflicts: 19</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| YousList | blocklist | hostname | 625 | 108 | 17.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 13.0K | 12.9% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 48 | 12.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 426 | 11.9% |
| Adaway | blocklist | hostname | 6.5K | 408 | 6.2% |
| WaLLy3K | blocklist | domain | 350 | 20 | 5.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.1K | 5.7% |
| hufilter | blocklist | hostname | 92 | 5 | 5.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 19 | 5.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.6K | 4.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 9 | 3.1% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 10 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.6K | 1.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 190 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 9 | 1.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.4K | 1.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 365 | 1.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 2.5K | 1.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 552 | 0.8% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 280 | 0.7% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 992 | 0.4% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 553 | 0.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 122 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 133 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 67 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 221 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 24 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 170 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 20 | 0.2% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 13 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 9 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 50 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 1 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 628 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 3 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 36 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 15 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 681 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 24 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 12 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 35 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 76 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 6 | 0.0% |

</details>

---

### DandelionSprout-Anti-Malware-List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 14.0K | Targets: 7 | Unique: 14.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Base filter | blocklist | adguard | 1.3K | 9 | 0.7% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 4 | 0.5% |
| HaGeZi Most Abused TLDs | blocklist | adguard | 446 | 2 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 7 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 1 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 1 | 0.0% |

</details>

---

### DandelionSprout_AdGuardHome_Whitelist

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 285 | Targets: 1 | Unique: 40 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| TogoFire_AD_Settings_whitelist | allowlist | adguard | 1.8K | 245 | 13.9% |

</details>

---

### DanMeUK_TorExitNodes

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.3K | Targets: 18 | Unique: 163 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 6 | 30.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 5 | 2.9% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 1 | 2.2% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 9 | 1.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 856 | 0.8% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 131 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 4 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 50 | 0.3% |
| Greensnow | blocklist | ipv4 | 1.9K | 5 | 0.3% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 28 | 0.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 19 | 0.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 2 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 2 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 2 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 1 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 4 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 21 | 0.0% |

</details>

---

### Dogino_Discord_Official

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 43 | Targets: 4 | Unique: 8 | Conflicts: 14</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 7 | 1.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 14 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 7 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 7 | 0.2% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.7K | Targets: 8 | Unique: 0 | Conflicts: 32</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 1.4K | 97.2% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 80 | 10.9% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 88 | 1.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 32 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 32 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 13 | 0.0% |

</details>

---

### DoH_IP_blocklists

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.1K | Targets: 9 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1.0K | 28.9% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 870 | 5.6% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 5 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1 | 0.0% |

</details>

---

### DoH_IP_list

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 731 | Targets: 7 | Unique: 0 | Conflicts: 22</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 26 | 39.4% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 559 | 8.5% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 81 | 5.6% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 80 | 4.8% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 22 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 22 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 15.4K | Targets: 10 | Unique: 11.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3.3K | 92.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 58 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 94 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 10 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.3K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 40 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 23 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 3 | 0.0% |

</details>

---

### DoH_VPN_Proxy_Bypass

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.4K | Targets: 38 | Unique: 10.1K | Conflicts: 12</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3.3K | 92.0% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 870 | 76.0% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 5 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 58 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 94 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 196 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 19 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 10 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 10 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 40 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 40 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 11 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 5 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 10 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 49 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 11 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 483 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 11 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |

</details>

---

### DShield

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 5.1K | 28.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 5.1K | 24.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 657 | 16.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 958 | 9.4% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 2.8K | 7.6% |
| Greensnow | blocklist | ipv4 | 1.9K | 119 | 6.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 686 | 4.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 3.0K | 2.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 322 | 2.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 23 | 1.2% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 1 | 0.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 6 | 0.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 6 | 0.3% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 2 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 1 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 19 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 7 | 0.0% |

</details>

---

### Easy Privacy

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 56.3K | Targets: 19 | Unique: 14.6K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | allowlist | adguard | 1 | 1 | 100.0% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.5K | 92.1% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 74.2% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 164 | 44.6% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 28.8K | 13.8% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 79 | 5.9% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 2.5K | 3.6% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 44 | 3.3% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 6.2K | 2.9% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 343 | 0.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 3 | 0.2% |
| CJX Annoyance | blocklist | adguard | 1.8K | 4 | 0.2% |
| abpvn_hosts | blocklist | adguard | 1.0K | 2 | 0.2% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 10 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 28 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 3 | 0.0% |

</details>

---

### EasyList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 70.9K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 69.7K | 39.7K | 56.9% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 51.2K | 24.5% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 39.7K | 18.2% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 136 | 10.2% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 49 | 3.3% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 3.2K | 2.6% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 669 | 1.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 2 | 0.5% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 72 | 0.4% |
| RedDragonWebDesign_block-everything | blocklist | adguard | 699 | 1 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 5 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 11 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.3K | 11 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 44 | 0.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |

</details>

---

### EmergingThreats_CompromisedIPs

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 22 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.8K | 97.1% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 104 | 35.5% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1.8K | 12.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 150 | 7.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 109 | 5.7% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 925 | 5.1% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 1.1K | 3.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 59 | 2.3% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 85 | 2.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1.6K | 1.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 194 | 1.2% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 60 | 0.6% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 78 | 0.5% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 38 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 12 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 6 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 22 | 0.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 6 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 1 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5 | Targets: 1 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 5 | 0.0% |

</details>

---

### ET_fwip

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.8K | 100.0% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.4% |

</details>

---

### fabriziosalmi_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 1.7K | Targets: 42 | Unique: 1.2K | Conflicts: 210</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| Dogino_Discord_Official | allowlist | domain | 43 | 14 | 32.6% |
| local_source_domain_allowlist | allowlist | domain | 42 | 13 | 31.0% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 3 | 27.3% |
| tranco | allowlist | domain_top | 500 | 120 | 24.0% |
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 2 | 11.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 56 | 7.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 11 | 2.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 10 | 2.0% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 3 | 1.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 3 | 0.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 9 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 6 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 8 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 42 | 0.1% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 25 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |

</details>

---

### FabrizioSalmi_DNS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 66 | Targets: 7 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 26 | 3.6% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 25 | 1.7% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 25 | 1.5% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 34 | 0.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 16 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 16 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 4 | 0.0% |

</details>

---

### FakeWebshopListHUN

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.2K | Targets: 19 | Unique: 4.8K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 8 | 8.7% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.2K | 0.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 25 | 0.4% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 14 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 21 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 26 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 20 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 7 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 23 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 15 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 14 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 22 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |

</details>

---

### Firehol_Botscout_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 172 | Targets: 10 | Unique: 113 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 3 | 0.6% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 5 | 0.4% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 2 | 0.2% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 1 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 12 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 6 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 7 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 20 | 0.0% |

</details>

---

### Firehol_CleanTalk

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 494 | Targets: 8 | Unique: 474 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 3 | 1.7% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 2 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 8 | 0.0% |

</details>

---

### Firehol_CleanTalk_Top20

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 20 | Targets: 8 | Unique: 1 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 6 | 0.5% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 1 | 0.1% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 2 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 1 | 0.0% |

</details>

---

### Firehol_GPF_Comics

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 973 | Targets: 23 | Unique: 481 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 12 | 1.4% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 2 | 1.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 29 | 1.1% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 2 | 0.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 7 | 0.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 4 | 0.3% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 1 | 0.3% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 6 | 0.3% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 178 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 30 | 0.2% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 73 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 15 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 28 | 0.1% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 23 | 0.1% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 15 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 11 | 0.1% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 2 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 2 | 0.0% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 48 | 0.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1 | 0.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 1 | 0.0% |

</details>

---

### Firehol_level1

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 4.6K | Targets: 2 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| spamhaus_drop | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.8% |
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.6K | 89.2% |

</details>

---

### Firehol_level2

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 18.2K | Targets: 30 | Unique: 0 | Conflicts: 975</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 1.6K | 84.7% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 241 | 82.3% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 713 | 82.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 962 | 50.9% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 957 | 50.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 925 | 49.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 8.8K | 42.7% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 6.3K | 37.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 944 | 23.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1.8K | 17.3% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 6.2K | 16.5% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 975 | 8.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 975 | 8.5% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1.1K | 7.9% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 12 | 7.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 7.1K | 6.7% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 793 | 5.3% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 108 | 4.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 30 | 3.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 28 | 2.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 40 | 1.5% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 80 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 1 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 35 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 74 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 2 | 0.0% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |

</details>

---

### Firehol_level3

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 20.6K | Targets: 28 | Unique: 0 | Conflicts: 53</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DShield | blocklist | ipv4_range_expand | 5.1K | 5.1K | 100.0% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 46 | 100.0% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.9K | 97.9% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1.8K | 96.0% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 9.8K | 65.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 8.8K | 48.7% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 101 | 34.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 1.3K | 30.7% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1.6K | 15.8% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 5.8K | 15.5% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 2.3K | 13.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 9.3K | 8.7% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 160 | 8.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 158 | 8.3% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 1.1K | 6.3% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 3 | 4.8% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 27 | 3.1% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 28 | 2.9% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 58 | 2.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 119 | 0.6% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 50 | 0.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 50 | 0.4% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 65 | 0.3% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 2 | 0.2% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 1 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 130 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |

</details>

---

### Firehol_SocksProxy_7d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.7K | Targets: 16 | Unique: 2.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 83 | 20.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 29 | 3.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 28 | 1.5% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 40 | 0.2% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 20 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1 | 0.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 2 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 328 | 0.1% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 7 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 1 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 30 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 2 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 1 | 0.0% |

</details>

---

### Firehol_SSLProxies_1d

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 405 | Targets: 9 | Unique: 245 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 83 | 3.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 1 | 0.6% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 2 | 0.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 14 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 1 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 54 | 0.0% |

</details>

---

### Frogeye-firstparty-trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.1K | Targets: 18 | Unique: 6.2K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 321 | 2.1% |
| Adaway | blocklist | hostname | 6.5K | 89 | 1.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.5K | 1.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1.8K | 0.9% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 2.3K | 0.8% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 19 | 0.5% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.1K | 0.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 351 | 0.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 56 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 135 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 51 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 24 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 100 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 13 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.6K | Targets: 19 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-annoyance | blocklist | domain | 352 | 289 | 82.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 390 | 10.9% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 486 | 1.5% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 204 | 1.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.6K | 0.7% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1.5K | 0.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1.6K | 0.7% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 398 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 586 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 185 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 66 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 26 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 2 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 4 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |

</details>

---

### GetAdmiral Domains Filter List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.6K | Targets: 9 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1.5K | 54.2% |
| Easy Privacy | blocklist | adguard | 56.3K | 1.5K | 2.7% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 1.6K | 0.7% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 1.5K | 0.7% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 26 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 66 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 2 | 0.0% |

</details>

---

### GlobalAntiScamOrg-blocklist-domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 11.2K | Targets: 19 | Unique: 7.5K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3.6K | 0.8% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 13 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 13 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### Greensnow

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 23 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 293 | 35 | 11.9% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 1.6K | 8.8% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 54 | 6.2% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 111 | 5.9% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 109 | 5.8% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 104 | 5.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 119 | 2.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 198 | 1.9% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 544 | 1.5% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 48 | 1.2% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 28 | 1.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 182 | 1.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 158 | 0.8% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 812 | 0.8% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 141 | 0.8% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 123 | 0.8% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 7 | 0.7% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 14 | 0.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 5 | 0.4% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 31 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 22 | 0.1% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 17 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 2 | 0.0% |

</details>

---

### HaGeZi Amazon Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 374 | Targets: 18 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 4 | 1.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 90 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 17 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 26 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 19 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 60 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 314 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 165 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 6 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 46 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 36 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 21 | 0.0% |

</details>

---

### HaGeZi Apple Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97 | Targets: 13 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 6 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 12 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 9 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 17 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 20 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 17 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 58 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 124.3K | Targets: 55 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 435 | 81.5% |
| phishing_army | blocklist | domain | 147.8K | 55.6K | 37.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 72.8K | 33.4% |
| kadantiscam | blocklist | domain | 53.4K | 13.7K | 25.6% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.5K | 23.7% |
| quidsup_notrack-malware | blocklist | domain | 125 | 23 | 18.4% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 2.5K | 17.5% |
| HaGeZi Pro | blocklist | domain | 240.7K | 34.5K | 14.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 33.0K | 13.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 13.4K | 13.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 44 | 8.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 18 | 6.9% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 42 | 5.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3.7K | 5.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.1K | 3.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 478 | 2.6% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 2.5K | 2.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 94 | 2.1% |
| YousList | blocklist | hostname | 625 | 13 | 2.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 104 | 2.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 132 | 2.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 4.2K | 2.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 486 | 1.9% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.6K | 1.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 221 | 1.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 57 | 1.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 95 | 1.6% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 243 | 1.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 145 | 1.3% |
| Spam404 | blocklist | domain | 8.1K | 103 | 1.3% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 106 | 0.7% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 10 | 0.7% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 94 | 0.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 490 | 0.6% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 3.1K | 0.5% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.7K | 0.4% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 142 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.5K | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.4K | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 60 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 20 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 733 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 2 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 115 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 221 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 86 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 4 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 4 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 4 | 0.0% |

</details>

---

### HaGeZi DNS TIF Mini

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 124.3K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 55.1K | 37.5% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 72.8K | 33.4% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 814 | 28.1% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 57.6K | 6.6% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 3.7K | 5.3% |
| EasyList | blocklist | adguard | 70.9K | 3.2K | 4.6% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 42 | 3.2% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1.1K | 3.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 4.2K | 2.0% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 10 | 0.7% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 94 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 60 | 0.3% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 3 | 0.2% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 2 | 0.1% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 2 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.3K | 28 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 3 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 3.6K | Targets: 6 | Unique: 265 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3.3K | 21.4% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 2 | 0.0% |

</details>

---

### HaGeZi Encrypted DNS Servers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 12 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1.0K | 90.2% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3.3K | 21.4% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 6 | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 9 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 50 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 26 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 2 | 0.0% |

</details>

---

### HaGeZi Gambling Only Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 746.0K | Targets: 38 | Unique: 732.4K | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1.1K | 42.5% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2.6K | 6.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 3.6K | 3.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 733 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.6K | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 308 | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 579 | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.7K | 374 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 12 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 17 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 12 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 110 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 679 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 21 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 6 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 648 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 752 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 141 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 74 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 11 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 28 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 19 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 3 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 20 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 8 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 3 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 7 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 10 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 22 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |

</details>

---

### HaGeZi Microsoft Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 399 | Targets: 15 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Dan Pollock's List | blocklist | hostname | 13.1K | 48 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 10 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 33 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 348 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 138 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 70 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 44 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 26 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 20 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 10 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 25 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 57 | 0.0% |

</details>

---

### HaGeZi Most Abused TLDs

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 446 | Targets: 1 | Unique: 444 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 2 | 0.0% |

</details>

---

### HaGeZi Pro

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 240.7K | Targets: 69 | Unique: 0 | Conflicts: 40</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 361 | 99.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 98.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 348 | 87.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 60.5K | 86.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 314 | 84.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.9K | 82.0% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 558 | 78.9% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| hufilter | blocklist | hostname | 92 | 64 | 69.6% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 58 | 59.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 73 | 58.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 102.1K | 46.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 85.2K | 41.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 114 | 38.8% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.9K | 37.1% |
| WaLLy3K | blocklist | domain | 350 | 123 | 35.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 10.6K | 33.3% |
| YousList | blocklist | hostname | 625 | 198 | 31.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 8.4K | 30.7% |
| Adaway | blocklist | hostname | 6.5K | 1.8K | 27.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 34.5K | 27.7% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 136 | 25.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 49.8K | 24.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.5K | 18.9% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2.3K | 15.3% |
| Spam404 | blocklist | domain | 8.1K | 1.2K | 15.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 11.3K | 15.0% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1.9K | 13.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 13.1K | 12.9% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 4.7K | 12.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 45 | 9.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1.1K | 7.4% |
| kadantiscam | blocklist | domain | 53.4K | 3.8K | 7.0% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 15 | 5.8% |
| phishing_army | blocklist | domain | 147.8K | 5.8K | 3.9% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 30 | 2.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 87 | 1.9% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 96 | 1.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4.7K | 1.9% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 204 | 1.8% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 5.3K | 1.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 62 | 1.6% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 62 | 1.6% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 90 | 1.5% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 92 | 1.5% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 50 | 1.4% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 258 | 1.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 196 | 1.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 219 | 1.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 661 | 0.9% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 555 | 0.9% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 948 | 0.9% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 25 | 0.9% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 6 | 0.8% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 173 | 0.7% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.7K | 0.4% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 5 | 0.4% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 602 | 0.3% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1.8K | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 26 | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.0K | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3.4K | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 374 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 39 | 0.0% |

</details>

---

### HaGeZi Xiaomi Tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 364 | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 109 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 21 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 361 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 22 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 87 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 3 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 16 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 8 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 24 | 0.0% |

</details>

---

### HaGeZi_DoH

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.4K | Targets: 8 | Unique: 0 | Conflicts: 32</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 1.4K | 84.4% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 25 | 37.9% |
| DoH_IP_list | blocklist | ipv4 | 731 | 81 | 11.1% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 94 | 1.4% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 32 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 32 | 0.3% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 13 | 0.0% |

</details>

---

### HaGeZi_TIF

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 37.4K | Targets: 32 | Unique: 0 | Conflicts: 33</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | ipv4 | 5 | 5 | 100.0% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 229 | 78.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 1.3K | 67.4% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1.1K | 59.7% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1.1K | 58.9% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 2.4K | 58.5% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 2.8K | 55.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 5.0K | 49.3% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 6.2K | 33.8% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 4.4K | 29.1% |
| Greensnow | blocklist | ipv4 | 1.9K | 544 | 28.6% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 5.8K | 28.2% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 3.8K | 26.5% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 4.8K | 26.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 4.3K | 25.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 4.7K | 25.2% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 15.3K | 14.4% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 99 | 11.4% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 2 | 10.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 131 | 10.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 73 | 7.5% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 7 | 4.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 94 | 3.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 335 | 1.7% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 20 | 0.7% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 2 | 0.5% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 13 | 0.3% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 33 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 33 | 0.3% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 614 | 0.2% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 1 | 0.0% |

</details>

---

### hkamran80_smarttv

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 294 | Targets: 23 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 4 | 1.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 23 | 0.6% |
| tranco | allowlist | domain_top | 500 | 3 | 0.6% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 3 | 0.4% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 1 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 21 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 30 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 45 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 53 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 20 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 21 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 17 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 104 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 96 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 114 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 15 | 0.0% |

</details>

---

### hufilter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 92 | Targets: 24 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 8 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 4 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 5 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 79 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 5 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 31 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 11 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 79 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 64 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 16 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 11 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 70 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |

</details>

---

### iam-py-test_my-filters-001-antitypo

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 833 | Targets: 3 | Unique: 827 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 4 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 1 | 0.0% |

</details>

---

### jarelllama_Scam-Blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 468.7K | Targets: 56 | Unique: 424.9K | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| FakeWebshopListHUN | blocklist | domain | 8.2K | 3.2K | 39.4% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 3.6K | 32.4% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 692 | 11.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 12 | 9.6% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1.1K | 7.3% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 10.8K | 4.5% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 166 | 3.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 118 | 2.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 514 | 1.9% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 9 | 1.7% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 76 | 1.7% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 1 | 1.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 1.7K | 1.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 3 | 1.2% |
| YousList | blocklist | hostname | 625 | 7 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.3K | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| phishing_army | blocklist | domain | 147.8K | 990 | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.7K | 0.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 25 | 0.7% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 115 | 0.6% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 632 | 0.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 98 | 0.5% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4.5K | 0.4% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 2.4K | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 5.3K | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 723 | 0.4% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 131 | 0.3% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 183 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 34 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 35 | 0.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 178 | 0.2% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1.6K | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 70 | 0.2% |
| Spam404 | blocklist | domain | 8.1K | 17 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 30 | 0.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 4 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 20 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 62 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 261 | 0.1% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 5 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 47 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 185 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 41 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 50 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 20 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 7 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 3 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### kadantiscam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 53.4K | Targets: 41 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 40.6K | 40.1% |
| phishing_army | blocklist | domain | 147.8K | 24.0K | 16.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 13.7K | 11.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 14.2K | 6.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 4 | 3.2% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 463 | 3.2% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 5 | 1.9% |
| HaGeZi Pro | blocklist | domain | 240.7K | 3.8K | 1.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 22 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 75 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 57 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 24 | 0.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 209 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 17 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 87 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 74 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 87 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 13 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 26 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 83 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 4 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 7 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 29 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 26 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 12 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 41 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 19 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 3 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 82 | 0.0% |

</details>

---

### Korlabs_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 499 | Targets: 33 | Unique: 0 | Conflicts: 23</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 65 | 15.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 175 | 3.8% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 128 | 2.1% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 7 | 1.0% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 10 | 0.6% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 15 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 49 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 4 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 45 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 44 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 11 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 16 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 5 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 9 | 0.0% |

</details>

---

### local_adg_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7 | Targets: 4 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Big | blocklist | adguard | 218.0K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 3 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 2 | 0.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 52 | Targets: 1 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | ipv4_from_domain | 52 | 52 | 100.0% |

</details>

---

### local_ai_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 26</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_blocklist | blocklist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 52 | Targets: 1 | Unique: 0 | Conflicts: 52</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | ipv4_from_domain | 52 | 52 | 100.0% |

</details>

---

### local_ai_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 24 | Targets: 5 | Unique: 0 | Conflicts: 29</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_ai_allowlist | allowlist | domain | 24 | 24 | 100.0% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |

</details>

---

### local_domain_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 7 | Targets: 21 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| YousList | blocklist | hostname | 625 | 1 | 0.2% |
| tranco | allowlist | domain_top | 500 | 1 | 0.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 5 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 5 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 5 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3 | 0.0% |
| Adaway | blocklist | hostname | 6.5K | 3 | 0.0% |

</details>

---

### local_miscellaneous_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 7 | Targets: 10 | Unique: 0 | Conflicts: 9</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1 | 0.0% |

</details>

---

### local_social_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 1 | Targets: 4 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |

</details>

---

### local_source_domain_allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 42 | Targets: 2 | Unique: 27 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 13 | 0.8% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |

</details>

---

### local_source_ipv4_allowlist

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 62 | Targets: 2 | Unique: 58 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 14.5K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 1 | 0.0% |

</details>

---

### Malicious URL Blocklist (URLHaus)

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 2.9K | Targets: 6 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Big | blocklist | adguard | 218.0K | 1.9K | 0.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 814 | 0.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 178 | 0.5% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 2.9K | 0.3% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 6 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 1 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 260.9K | Targets: 38 | Unique: 245.8K | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 4.4K | 86.6% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 23 | 50.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 7.9K | 40.4% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 54 | 13.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 328 | 12.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 4 | 6.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4_cidr_expand | 100 | 6 | 6.0% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 48 | 4.9% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 9 | 3.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 441 | 2.4% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 21 | 1.6% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 614 | 1.6% |
| local_source_ipv4_allowlist | allowlist | ipv4 | 62 | 1 | 1.6% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 13 | 1.5% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 2 | 1.2% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 187 | 1.1% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 35 | 0.9% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 13 | 0.9% |
| Greensnow | blocklist | ipv4 | 1.9K | 17 | 0.9% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 13 | 0.8% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 19 | 0.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 130 | 0.6% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 524 | 0.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 10 | 0.5% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.6K | 45 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 52 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 42 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 74 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 2 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 27 | 0.2% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 43 | 0.2% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 2 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 2 | 0.1% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 8 | 0.1% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 7 | 0.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 2 | 0.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 2 | 0.0% |

</details>

---

### Maltrail_StaticTrails

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.5M | Targets: 59 | Unique: 0 | Conflicts: 25</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.2M | 97.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 4.0K | 80.7% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 273.4K | 48.5% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.5% |
| quidsup_notrack-malware | blocklist | domain | 125 | 34 | 27.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 24.2K | 22.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 4.8K | 19.1% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 54 | 10.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 19.5K | 8.1% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 11 | 6.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2.2K | 5.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1.5K | 5.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 681 | 5.2% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 4.4K | 3.6% |
| WaLLy3K | blocklist | domain | 350 | 12 | 3.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 483 | 3.1% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 12 | 2.9% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 265 | 2.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 4.0K | 1.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 9 | 1.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 3.4K | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.1K | 1.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1.3K | 1.3% |
| Spam404 | blocklist | domain | 8.1K | 99 | 1.2% |
| tranco | allowlist | domain_top | 500 | 6 | 1.2% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 5.3K | 1.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 7 | 1.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 297 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 125 | 0.7% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1.1K | 0.6% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 94 | 0.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 24 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 316 | 0.5% |
| YousList | blocklist | hostname | 625 | 3 | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 26 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 24 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| phishing_army | blocklist | domain | 147.8K | 491 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 542 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 23 | 0.2% |
| kadantiscam | blocklist | domain | 53.4K | 87 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 3 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 39 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 222 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 9 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 752 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 33 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |

</details>

---

### Maltrail_StaticTrails_Domains

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.2M | Targets: 47 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.2M | 80.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3.9K | 78.5% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 213.9K | 37.9% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 5.0K | 27.4% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 17.6K | 16.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 18 | 14.4% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 2.4K | 9.5% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 43 | 8.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 17.1K | 7.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 628 | 4.8% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.2K | 3.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 3.5K | 2.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 425 | 1.6% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.6K | 1.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1.2K | 1.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 128 | 1.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4.5K | 1.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 125 | 0.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 4 | 0.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 2.0K | 0.8% |
| WaLLy3K | blocklist | domain | 350 | 2 | 0.6% |
| Spam404 | blocklist | domain | 8.1K | 46 | 0.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 626 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 201 | 0.3% |
| phishing_army | blocklist | domain | 147.8K | 504 | 0.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 339 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| kadantiscam | blocklist | domain | 53.4K | 82 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 9 | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 175 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 93 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 679 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 21 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 13 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 19 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 18 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 5 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |

</details>

---

### malware-filter_phishing-filter

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 14.5K | Targets: 30 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 106 | 40.8% |
| phishing_army | blocklist | domain | 147.8K | 10.9K | 7.4% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 11.0K | 5.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 15 | 3.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 2.5K | 2.0% |
| kadantiscam | blocklist | domain | 53.4K | 463 | 0.9% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 286 | 0.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.9K | 0.8% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 21 | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 17 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1.1K | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 20 | 0.1% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 176 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 139 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 124 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 82 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 94 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 125 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 33 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 10 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 218.0K | Targets: 26 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | adguard | 69.7K | 69.7K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1.6K | 98.2% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 2.0K | 72.3% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 1.9K | 66.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 802 | 59.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 72.8K | 58.6% |
| EasyList | blocklist | adguard | 70.9K | 39.7K | 56.0% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 66.5K | 45.2% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 537 | 40.3% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 68.4K | 32.8% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 64 | 17.4% |
| Easy Privacy | blocklist | adguard | 56.3K | 6.2K | 11.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 3.9K | 10.5% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 68.4K | 7.8% |
| CJX Annoyance | blocklist | adguard | 1.8K | 55 | 3.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 28 | 2.7% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 35 | 2.4% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 16 | 1.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 62 | 0.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 131 | 0.7% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 9 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 40 | 0.3% |
| AdBlockID | blocklist | adguard | 3.8K | 9 | 0.2% |
| iam-py-test_my-filters-001-antitypo | blocklist | adguard | 833 | 1 | 0.1% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 7 | 0.1% |

</details>

---

### OISD Blocklist Big

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 218.0K | Targets: 67 | Unique: 0 | Conflicts: 21</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 69.7K | 99.9% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1.6K | 99.0% |
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 299 | 84.9% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 449 | 84.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 537 | 76.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 11.0K | 75.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.4K | 65.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 72.8K | 58.6% |
| phishing_army | blocklist | domain | 147.8K | 67.4K | 45.6% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| HaGeZi Pro | blocklist | domain | 240.7K | 102.1K | 42.4% |
| YousList | blocklist | hostname | 625 | 245 | 39.2% |
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 104 | 35.4% |
| WaLLy3K | blocklist | domain | 350 | 118 | 33.7% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.3K | 33.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 68.4K | 32.9% |
| Adaway | blocklist | hostname | 6.5K | 2.1K | 32.5% |
| kadantiscam | blocklist | domain | 53.4K | 14.2K | 26.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 8.2K | 25.6% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 87 | 23.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6.3K | 23.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 22.4K | 22.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 20 | 20.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 15.2K | 20.1% |
| Spam404 | blocklist | domain | 8.1K | 1.5K | 18.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2.4K | 18.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 36.5K | 18.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 42.3K | 17.6% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 57 | 14.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 3.9K | 10.5% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.5K | 9.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 36 | 9.6% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 17 | 6.5% |
| tranco | allowlist | domain_top | 500 | 14 | 2.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 11 | 2.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 467 | 1.9% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 204 | 1.8% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 1.9K | 1.7% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 86 | 1.4% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 16 | 1.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 38 | 1.0% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 7 | 1.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 131 | 0.7% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 100 | 0.7% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 380 | 0.6% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 444 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.3K | 0.5% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 17 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 1.3K | 0.4% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 2.1K | 0.4% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 22 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 40 | 0.3% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 14 | 0.3% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 9 | 0.3% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 9 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.0K | 0.3% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 12 | 0.2% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 45 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.6K | 0.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 298 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 579 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1 | 0.1% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 5 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 45 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 17.8K | Targets: 38 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 5.4K | 8.8% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 5.9K | 7.7% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 11.7K | 5.4% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 24 | 1.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 21 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| Torrent Trackers | blocklist | domain | 519 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 59 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 220 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 131 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 8 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 54 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 119 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 18 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 102 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 219 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 22 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 9 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 4 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 5 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 11 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 32 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 20 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 7 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 12 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 60 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |

</details>

---

### OISD Blocklist NSFW Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 17.8K | Targets: 10 | Unique: 17.2K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 24 | 1.6% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 102 | 0.1% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 54 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 119 | 0.1% |
| EasyList | blocklist | adguard | 70.9K | 72 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 131 | 0.1% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 1 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 60 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 12 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 3 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 69.7K | Targets: 63 | Unique: 0 | Conflicts: 16</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| hufilter | blocklist | hostname | 92 | 79 | 85.9% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 537 | 76.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1.6K | 45.2% |
| local_domain_blocklist | blocklist | domain | 7 | 3 | 42.9% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 69.7K | 32.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 63.2K | 30.4% |
| HaGeZi Pro | blocklist | domain | 240.7K | 60.5K | 25.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4.6K | 24.9% |
| quidsup_notrack-malware | blocklist | domain | 125 | 24 | 19.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 5.7K | 17.9% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 17 | 17.5% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29.9K | 14.7% |
| YousList | blocklist | hostname | 625 | 83 | 13.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 3.3K | 12.3% |
| Adaway | blocklist | hostname | 6.5K | 690 | 10.6% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 26 | 7.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.1K | 7.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 25 | 6.3% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 22 | 6.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 15 | 5.1% |
| WaLLy3K | blocklist | domain | 350 | 17 | 4.9% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.7K | 4.5% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 552 | 4.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 66 | 4.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3.0K | 3.9% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 3.5K | 3.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 3.7K | 3.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 11 | 2.9% |
| tranco | allowlist | domain_top | 500 | 11 | 2.2% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 30 | 0.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 5 | 0.7% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 74 | 0.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 102 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 6 | 0.4% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 1.1K | 0.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 51 | 0.3% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 255 | 0.3% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 213 | 0.3% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 167 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 12 | 0.2% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 7 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 117 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 93 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 26 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 4 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 316 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 183 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 40 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 146 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 11 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 3 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 2 | 0.0% |

</details>

---

### OISD Blocklist Small

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 69.7K | Targets: 24 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 806 | 60.2% |
| EasyList | blocklist | adguard | 70.9K | 39.7K | 56.0% |
| local_adg_blocklist | blocklist | adguard | 7 | 3 | 42.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 537 | 40.3% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 69.7K | 32.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 63.2K | 30.3% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 42 | 11.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1.7K | 4.5% |
| Easy Privacy | blocklist | adguard | 56.3K | 2.5K | 4.4% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 66 | 4.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 3.7K | 3.0% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 59 | 2.1% |
| abpvn_hosts | blocklist | adguard | 1.0K | 21 | 2.0% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 26 | 1.8% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 102 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 6 | 0.4% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 20 | 0.3% |
| CJX Annoyance | blocklist | adguard | 1.8K | 3 | 0.2% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 11 | 0.1% |
| AdBlockID | blocklist | adguard | 3.8K | 4 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 80 | 0.0% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 3 | 0.0% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 1 | 0.0% |

</details>

---

### OpenPhish_Feed

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 260 | Targets: 17 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 106 | 0.7% |
| phishing_army | blocklist | domain | 147.8K | 240 | 0.2% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 1 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 23 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 5 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 15 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 3 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 17 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 18 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 1 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 6 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 3 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |

</details>

---

### pexcn Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 84 | Targets: 5 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 84 | 71.2% |
| Torrent Trackers | blocklist | domain | 519 | 77 | 14.8% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 37.5K | Targets: 24 | Unique: 24.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_adg_blocklist | blocklist | adguard | 7 | 2 | 28.6% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 178 | 6.2% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 71 | 5.3% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 35 | 2.6% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 1.7K | 2.4% |
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 7 | 1.9% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 3.9K | 1.8% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 26 | 1.6% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 2.4K | 1.1% |
| EasyList | blocklist | adguard | 70.9K | 669 | 0.9% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 1.1K | 0.9% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 25 | 0.9% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 11 | 0.7% |
| Easy Privacy | blocklist | adguard | 56.3K | 343 | 0.6% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 58 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 54 | 0.3% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 468 | 0.3% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 1.5K | 0.2% |
| abpvn_hosts | blocklist | adguard | 1.0K | 1 | 0.1% |
| CJX Annoyance | blocklist | adguard | 1.8K | 1 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | adguard | 3.6K | 3 | 0.1% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 2 | 0.0% |
| AdBlockID | blocklist | adguard | 3.8K | 1 | 0.0% |

</details>

---

### ph00lt0_blocklist

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 37.5K | Targets: 76 | Unique: 0 | Conflicts: 165</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 700 | 19.6% |
| tranco | allowlist | domain_top | 500 | 81 | 16.2% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 58 | 10.9% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 49 | 9.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 23 | 8.8% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.3K | 8.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.5K | 8.3% |
| quidsup_notrack-malware | blocklist | domain | 125 | 10 | 8.0% |
| Adaway | blocklist | hostname | 6.5K | 520 | 8.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 7 | 7.2% |
| YousList | blocklist | hostname | 625 | 42 | 6.7% |
| hufilter | blocklist | hostname | 92 | 6 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 17 | 5.8% |
| WaLLy3K | blocklist | domain | 350 | 19 | 5.4% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 146 | 5.4% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 35 | 5.0% |
| local_ai_blocklist | blocklist | domain | 24 | 1 | 4.2% |
| local_ai_allowlist | allowlist | domain | 24 | 1 | 4.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 27 | 3.7% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 10 | 2.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 42 | 2.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1.7K | 2.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 10 | 2.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 4.4K | 2.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 280 | 2.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 499 | 2.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 286 | 2.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 4.7K | 1.9% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.4K | 1.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 3.9K | 1.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1.6K | 1.6% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 6 | 1.6% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 26 | 1.6% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 68 | 1.5% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 2.4K | 1.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 59 | 1.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 1.1K | 0.9% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 5.3K | 0.9% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 164 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 535 | 0.5% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 17 | 0.4% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 58 | 0.4% |
| phishing_army | blocklist | domain | 147.8K | 469 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 54 | 0.3% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 2.6K | 0.3% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 24 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 10 | 0.2% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 21 | 0.2% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 96 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2.2K | 0.1% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 3 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 5 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.2K | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 79 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 75 | 0.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 274 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 7 | 0.1% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 78 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 131 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 3 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 60 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 9 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |

</details>

---

### phishing_army

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 147.8K | Targets: 36 | Unique: 0 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 240 | 92.3% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 10.9K | 75.3% |
| kadantiscam | blocklist | domain | 53.4K | 24.0K | 44.9% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 55.6K | 44.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 67.4K | 30.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 63.6K | 26.5% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 23.9K | 23.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 16 | 3.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 5.8K | 2.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 469 | 1.3% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 714 | 0.7% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 23 | 0.5% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 2 | 0.4% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 17 | 0.3% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 990 | 0.2% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 29 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 460 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 8 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 3 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 20 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 12 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 6 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 491 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 67 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 504 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1 | 0.0% |

</details>

---

### Public_DNS4

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 6.6K | Targets: 14 | Unique: 5.7K | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DoH_IP_list | blocklist | ipv4 | 731 | 559 | 76.5% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 34 | 51.5% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 94 | 6.5% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 88 | 5.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 28 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 28 | 0.2% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 2 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 2 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 8 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 3 | 0.0% |

</details>

---

### quidsup_notrack-annoyance

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 352 | Targets: 18 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 289 | 17.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 142 | 4.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 76 | 0.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 47 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 47 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 145 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 67 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 299 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 299 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 241 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 296 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 26 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |

</details>

---

### quidsup_notrack-malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 125 | Targets: 27 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 9 | 0.3% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 46 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 13 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 4 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 14 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 73 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 12 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 8 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 28 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 23 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 29 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 24 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 10 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 20 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 7 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 34 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 46 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |

</details>

---

### quidsup_notrack-tracker

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 15.2K | Targets: 55 | Unique: 0 | Conflicts: 47</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 577 | 16.2% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 350 | 35 | 10.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 33 | 8.3% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 8 | 8.2% |
| hkamran80_smarttv | blocklist | domain | 294 | 21 | 7.1% |
| tranco | allowlist | domain_top | 500 | 34 | 6.8% |
| Adaway | blocklist | hostname | 6.5K | 433 | 6.6% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1.2K | 6.3% |
| YousList | blocklist | hostname | 625 | 21 | 3.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.3K | 3.4% |
| hufilter | blocklist | hostname | 92 | 3 | 3.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 913 | 2.9% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 10 | 2.7% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 2 | 2.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 321 | 2.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.7K | 1.8% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 12 | 1.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1.1K | 1.6% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 6 | 1.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 190 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 990 | 1.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1.2K | 1.2% |
| pexcn Torrent Trackers | blocklist | domain_url | 84 | 1 | 1.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 2.3K | 1.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 2.1K | 1.0% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 1 | 0.8% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1.5K | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 26 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 154 | 0.6% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| Torrent Trackers | blocklist | domain | 519 | 2 | 0.4% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 4 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 584 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 106 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 22 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 30 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 23 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 8 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 7 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 25 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 6 | 0.0% |

</details>

---

### RedDragonWebDesign_block-everything

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 699 | Targets: 1 | Unique: 698 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 70.9K | 1 | 0.0% |

</details>

---

### RPiList_specials-malware

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 871.9K | Targets: 17 | Unique: 612.7K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 2.9K | 99.5% |
| RPiList_specials-phishing | blocklist | adguard | 147.0K | 128.5K | 87.4% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 57.6K | 46.3% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 68.4K | 31.4% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 1.5K | 3.9% |
| AdGuard Base filter | blocklist | adguard | 1.3K | 8 | 0.6% |
| ShadowWhisperer's Dating List | blocklist | adguard_domain | 1.5K | 3 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 12 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 80 | 0.1% |
| Ukrainian Ad Filter | blocklist | adguard | 1.5K | 1 | 0.1% |
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 2 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | adguard | 15.4K | 23 | 0.1% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 227 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| EasyList | blocklist | adguard | 70.9K | 44 | 0.1% |
| Easy Privacy | blocklist | adguard | 56.3K | 3 | 0.0% |
| DandelionSprout-Anti-Malware-List | blocklist | adguard | 14.0K | 1 | 0.0% |

</details>

---

### RPiList_specials-phishing

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 147.0K | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 55.1K | 44.3% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 66.5K | 30.5% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 128.5K | 14.7% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 468 | 1.2% |
| Malicious URL Blocklist (URLHaus) | blocklist | adguard | 2.9K | 6 | 0.2% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 12 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 2 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 3 | 0.0% |

</details>

---

### Rutgers_DROP

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 1.9K | Targets: 24 | Unique: 0 | Conflicts: 120</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 293 | 104 | 35.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 153 | 8.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 150 | 8.0% |
| Greensnow | blocklist | ipv4 | 1.9K | 104 | 5.5% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 957 | 5.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 374 | 3.7% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 1.3K | 3.4% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 389 | 2.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 76 | 1.9% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 199 | 1.2% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 160 | 1.1% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 120 | 1.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 120 | 1.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 983 | 0.9% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 6 | 0.6% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 1 | 0.6% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 23 | 0.4% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 9 | 0.4% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 69 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 26 | 0.2% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 19 | 0.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 2 | 0.1% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 10 | 0.0% |

</details>

---

### ScriptzTeam_BadIPS

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 2.6K | Targets: 16 | Unique: 1.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Strong | blocklist | ipv4 | 293 | 59 | 20.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 59 | 3.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 59 | 3.1% |
| Greensnow | blocklist | ipv4 | 1.9K | 14 | 0.7% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 108 | 0.6% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 9 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 58 | 0.4% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 94 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 23 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 129 | 0.1% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 8 | 0.0% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 19 | 0.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 8 | 0.0% |

</details>

---

### Sefinek_Known_Bots_IP

<details>
<summary>List Type: allowlist | Source Type: ipv4 | Total: 11.5K | Targets: 22 | Unique: 0 | Conflicts: 13.3K</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 11.5K | 100.0% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 11.5K | 100.0% |
| FabrizioSalmi_DNS | blocklist | ipv4 | 66 | 16 | 24.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 120 | 6.3% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 975 | 5.4% |
| DoH_IP_list | blocklist | ipv4 | 731 | 22 | 3.0% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 32 | 2.2% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 32 | 1.9% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 282 | 1.6% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 28 | 0.4% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 15 | 0.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 28 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 56 | 0.3% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 50 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 17 | 0.1% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 1 | 0.1% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 1 | 0.1% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 33 | 0.1% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 10 | 0.0% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 43 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 2 | 0.0% |

</details>

---

### Sentinel_Greylist

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 10.2K | Targets: 26 | Unique: 0 | Conflicts: 28</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 827 | 20.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 374 | 19.8% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 958 | 18.7% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 48 | 16.4% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 5.0K | 13.4% |
| Greensnow | blocklist | ipv4 | 1.9K | 198 | 10.4% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 1.8K | 9.7% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 1.6K | 7.8% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 1.2K | 7.4% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 1.1K | 7.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 1.2K | 6.9% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 6.7K | 6.2% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 799 | 5.5% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 48 | 5.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 63 | 3.3% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 60 | 3.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 15 | 1.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 158 | 0.8% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 89 | 0.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 4 | 0.3% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 28 | 0.2% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 28 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 42 | 0.0% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 1 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 1 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.4K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | adguard | 17.8K | 24 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 16 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 6 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 2 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 3 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 10 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 2 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 10 | 0.0% |

</details>

---

### ShadowWhisperer's Dating List

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 1.5K | Targets: 19 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 12 | 0.3% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 24 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 14 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 30 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 16 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 10 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 16 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 20 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 4 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 10 | 0.0% |

</details>

---

### ShadowWhisperer_Allowlist

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 721 | Targets: 39 | Unique: 383 | Conflicts: 265</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_windows | allowlist | domain | 9 | 1 | 11.1% |
| AdGuardTeam_HttpsExclusions_firefox | allowlist | domain | 18 | 1 | 5.6% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 56 | 3.3% |
| AdGuardTeam_HttpsExclusions_issues | allowlist | domain | 67 | 2 | 3.0% |
| tranco | allowlist | domain_top | 500 | 10 | 2.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 7 | 1.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 2 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| WaLLy3K | blocklist | domain | 350 | 3 | 0.9% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 2 | 0.5% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 20 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 11 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 14 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 27 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 5 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 10 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 9 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 27 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 7 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 31 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 10 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Ads

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 31.9K | Targets: 55 | Unique: 0 | Conflicts: 20</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 486 | 30.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 982 | 27.5% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 161 | 22.8% |
| WaLLy3K | blocklist | domain | 350 | 54 | 15.4% |
| YousList | blocklist | hostname | 625 | 92 | 14.7% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 47 | 13.4% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.0K | 10.9% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 5.7K | 8.2% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 7 | 7.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 26 | 7.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 20 | 6.8% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 26 | 6.5% |
| Adaway | blocklist | hostname | 6.5K | 409 | 6.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 913 | 6.0% |
| quidsup_notrack-malware | blocklist | domain | 125 | 7 | 5.6% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2.0K | 5.3% |
| HaGeZi Pro | blocklist | domain | 240.7K | 10.6K | 4.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 8.1K | 4.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 8.1K | 3.9% |
| tranco | allowlist | domain_top | 500 | 19 | 3.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 8.2K | 3.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 365 | 2.8% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 1.8K | 2.4% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 2.0K | 1.9% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 4 | 1.0% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 3 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 15 | 0.4% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 59 | 0.3% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 173 | 0.2% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 134 | 0.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 22 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 142 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 206 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 13 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 15 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 21 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 12 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 297 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 10 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 70 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 43 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 3 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 218.0K | Targets: 33 | Unique: 164.6K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 11.7K | 65.7% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 18.3K | 29.9% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 20.4K | 26.5% |
| HaGeZi Pro | blocklist | domain | 240.7K | 602 | 0.3% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 2 | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 221 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 117 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 459 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 78 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 72 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 15 | 0.1% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 5 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 298 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 203 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 10 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 52 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 104 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 222 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 28 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 24 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 143 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 185 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 5 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 3 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 19 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 175 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Malware

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 27.2K | Targets: 44 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 46 | 36.8% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 41 | 5.8% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 6.5K | 5.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3.3K | 4.8% |
| HaGeZi Pro | blocklist | domain | 240.7K | 8.4K | 3.5% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 6.3K | 2.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 524 | 2.8% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 3.6K | 1.8% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3.2K | 1.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 48 | 1.3% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 4 | 1.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 154 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 67 | 0.5% |
| Spam404 | blocklist | domain | 8.1K | 30 | 0.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 164 | 0.4% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 33 | 0.3% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 127 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 168 | 0.2% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 243 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 22 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 514 | 0.1% |
| kadantiscam | blocklist | domain | 53.4K | 57 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 11 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 10 | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.5K | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 34 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 29 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 114 | 0.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 1 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 17 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 7 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 6 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 8 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 197 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 425 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 4 | 0.0% |

</details>

---

### ShadowWhisperer_BlockLists Scam

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.2K | Targets: 30 | Unique: 4.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 897 | 0.9% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 25 | 0.3% |
| Spam404 | blocklist | domain | 8.1K | 14 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 132 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 142 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 21 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 692 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 12 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 92 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 12 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 14 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 10 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 10 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 86 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 7 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 12 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 6 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 13 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 2 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 2 | 0.0% |

</details>

---

### ShadowWhisperer_UrlShortener

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 6.0K | Targets: 28 | Unique: 1.2K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4.1K | 90.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 128 | 25.7% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 16 | 3.8% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 2 | 0.8% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 59 | 0.2% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 95 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 17 | 0.1% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 9 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 12 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 9 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 90 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 5 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 118 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 2 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 17 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 7 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 5 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 2 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 26 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 25 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 9 | 0.0% |

</details>

---

### Sinfonietta_Adult

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 61.2K | Targets: 44 | Unique: 0 | Conflicts: 3</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Porn | blocklist | hostname | 76.8K | 61.2K | 79.6% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 5.4K | 30.2% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 18.3K | 8.4% |
| pexcn Torrent Trackers | blocklist | domain_url | 84 | 2 | 2.4% |
| YousList | blocklist | hostname | 625 | 11 | 1.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 63 | 1.8% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 2 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 876 | 1.2% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 14 | 1.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 122 | 0.9% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 141 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 615 | 0.6% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 134 | 0.4% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 213 | 0.3% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 563 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 14 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 555 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 13 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 380 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 79 | 0.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 86 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 22 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 272 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 29 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 47 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 11 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 13 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 13 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 7 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 1 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 40 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 19 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 33 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |

</details>

---

### Sinfonietta_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 2.7K | Targets: 20 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 2.7K | 2.7% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 146 | 0.4% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 1.1K | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 2 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 9 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 25 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 4 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 18 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 4 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 2 | 0.0% |

</details>

---

### Sinfonietta_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 33 | Unique: 0 | Conflicts: 91</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 32 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 30 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 17 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 62 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 38 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 36 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |

</details>

---

### Spam404

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 8.1K | Targets: 31 | Unique: 4.9K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 1.5K | 0.7% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.2K | 0.5% |
| WaLLy3K | blocklist | domain | 350 | 1 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 30 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 52 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 103 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 6 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 46 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 16 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 21 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 17 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 99 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 7 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 4 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 5 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 22 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 11 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 18 | 0.0% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 1 | 0.0% |

</details>

---

### spamhaus_drop

<details>
<summary>List Type: blocklist | Source Type: cidr_ipv4 | Total: 1.8K | Targets: 2 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ET_fwip | blocklist | cidr_ipv4 | 1.8K | 1.8K | 98.9% |
| Firehol_level1 | blocklist | cidr_ipv4 | 4.6K | 1.6K | 34.3% |

</details>

---

### Stamparm_Blackbook

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 18.1K | Targets: 27 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 2.4K | 47.9% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 17.6K | 7.4% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 3 | 0.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 5.0K | 0.4% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 5.0K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 243 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 140 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 258 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 390 | 0.1% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 2 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 45 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 6 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 9 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 4 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 115 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 17 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 17 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 20 | 0.0% |

</details>

---

### StevenBlack_Fake_Gambling

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 101.3K | Targets: 68 | Unique: 0 | Conflicts: 75</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 2.7K | 100.0% |
| Adaway | blocklist | hostname | 6.5K | 6.5K | 99.7% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 13.0K | 99.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 3.5K | 99.0% |
| local_domain_blocklist | blocklist | domain | 7 | 6 | 85.7% |
| kadantiscam | blocklist | domain | 53.4K | 40.6K | 76.1% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 145 | 41.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 7.6K | 41.0% |
| YousList | blocklist | hostname | 625 | 241 | 38.6% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 20.7K | 27.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 398 | 24.5% |
| WaLLy3K | blocklist | domain | 350 | 84 | 24.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 53 | 18.0% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 70 | 17.5% |
| phishing_army | blocklist | domain | 147.8K | 23.9K | 16.1% |
| quidsup_notrack-malware | blocklist | domain | 125 | 20 | 16.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 897 | 14.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 46 | 12.3% |
| hufilter | blocklist | hostname | 92 | 11 | 12.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 13.4K | 10.8% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 22.4K | 10.3% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 9 | 9.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1.2K | 8.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 13.2K | 6.5% |
| tranco | allowlist | domain_top | 500 | 31 | 6.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 2.0K | 6.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 13.1K | 5.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3.5K | 5.0% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 33 | 4.7% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 16 | 4.4% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.6K | 4.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 31 | 4.3% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 5.0K | 2.4% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 351 | 2.3% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 3 | 1.2% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 5 | 1.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 615 | 1.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 703 | 0.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 243 | 0.9% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 124 | 0.9% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 32 | 0.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 11 | 0.7% |
| Spam404 | blocklist | domain | 8.1K | 52 | 0.6% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 1.3K | 0.5% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 3.6K | 0.5% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 2 | 0.5% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 4 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 809 | 0.3% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 40 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 14 | 0.2% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 32 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 271 | 0.2% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1.2K | 0.1% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.3K | 0.1% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 7 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 20 | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 74 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 281 | 0.0% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 1 | 0.0% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 6 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 9 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 4 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 104 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 178 | 0.0% |

</details>

---

### StevenBlack_Porn

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 76.8K | Targets: 47 | Unique: 0 | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 61.2K | 100.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 5.9K | 33.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 20.4K | 9.3% |
| pexcn Torrent Trackers | blocklist | domain_url | 84 | 2 | 2.4% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 71 | 2.0% |
| YousList | blocklist | hostname | 625 | 12 | 1.9% |
| Torrent Trackers | blocklist | domain | 519 | 9 | 1.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 2 | 1.7% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 958 | 1.3% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 16 | 1.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 133 | 1.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 157 | 0.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 703 | 0.7% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 173 | 0.5% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 255 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 669 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 96 | 0.3% |
| HaGeZi Pro | blocklist | domain | 240.7K | 661 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 16 | 0.2% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 14 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 339 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 444 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 25 | 0.2% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 34 | 0.1% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 10 | 0.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 2 | 0.1% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 115 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 2 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 49 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 18 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 50 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 1 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 14 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 13 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 39 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 42 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 2 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 8 | 0.0% |

</details>

---

### StevenBlack_Social

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.8K | Targets: 33 | Unique: 0 | Conflicts: 91</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_social_allowlist | allowlist | domain | 1 | 1 | 100.0% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 3.8K | 100.0% |
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| tranco | allowlist | domain_top | 500 | 27 | 5.4% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 5 | 5.2% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 20 | 2.8% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 30 | 1.8% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 12 | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 3 | 0.6% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 14 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 25 | 0.4% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 26 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 42 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 41 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 15 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 2 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 32 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 36 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 77 | 0.0% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 1 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 17 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 38 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 30 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 2 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 62 | 0.0% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |

</details>

---

### ThreatFox_Hostfile

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 25.0K | Targets: 25 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 137 | 25.7% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 3.5K | 3.2% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 14.5K | 2.6% |
| quidsup_notrack-malware | blocklist | domain | 125 | 2 | 1.6% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 499 | 1.3% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 5 | 0.7% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 486 | 0.4% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 13 | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.8K | 0.3% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2.4K | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 467 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 576 | 0.2% |
| HaGeZi Pro | blocklist | domain | 240.7K | 173 | 0.1% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 20 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 124 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 7 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 1 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 4 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 3 | 0.0% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 21 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 29 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 6 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 1 | 0.0% |

</details>

---

### ThreatView_Domain_High-Confidence

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 564.2K | Targets: 49 | Unique: 4.4K | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 14.5K | 57.8% |
| URLHaus (Abuse.ch) | blocklist | hostname | 534 | 216 | 40.4% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 32.4K | 29.6% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 273.4K | 18.6% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 213.9K | 17.6% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 5.3K | 14.2% |
| Viriback_Dump | blocklist | domain_csv_http_url_find | 5.0K | 442 | 8.9% |
| quidsup_notrack-malware | blocklist | domain | 125 | 8 | 6.4% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 6.3K | 2.6% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 3.1K | 2.5% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 390 | 2.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.1K | 1.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 1.8K | 0.8% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 4 | 0.8% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 5 | 0.7% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 197 | 0.7% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 82 | 0.6% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 2.4K | 0.5% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 25 | 0.4% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 743 | 0.4% |
| OpenPhish_Feed | blocklist | domain_http_url | 260 | 1 | 0.4% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 11 | 0.3% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 36 | 0.3% |
| phishing_army | blocklist | domain | 147.8K | 460 | 0.3% |
| FakeWebshopListHUN | blocklist | domain | 8.2K | 23 | 0.3% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 15 | 0.3% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 40 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 281 | 0.3% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 10 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 146 | 0.2% |
| kadantiscam | blocklist | domain | 53.4K | 87 | 0.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 258 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 43 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 648 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 1 | 0.1% |
| Spam404 | blocklist | domain | 8.1K | 6 | 0.1% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 143 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 40 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 49 | 0.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 12 | 0.1% |
| Adaway | blocklist | hostname | 6.5K | 1 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 26 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 5 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 2 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |

</details>

---

### ThreatView_IP_HighConfidence

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 16.8K | Targets: 29 | Unique: 0 | Conflicts: 56</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| BlockListDE_Brute | blocklist | ipv4 | 869 | 313 | 36.0% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 6.3K | 34.7% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 3.3K | 21.9% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 2.3K | 15.7% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 686 | 13.4% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 1.2K | 12.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 496 | 12.1% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 4.3K | 11.5% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 199 | 10.5% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 199 | 10.5% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 194 | 10.3% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 29 | 9.9% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 1.8K | 8.8% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 1.4K | 7.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 141 | 7.4% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 7.0K | 6.5% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| Firehol_Botscout_1d | blocklist | ipv4 | 172 | 6 | 3.5% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 19 | 1.5% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 11 | 1.1% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 23 | 0.9% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 56 | 0.5% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 56 | 0.5% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 83 | 0.4% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 50 | 0.3% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 7 | 0.3% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 1 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 187 | 0.1% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 1 | 0.0% |

</details>

---

### TogoFire_AD_Settings_whitelist

<details>
<summary>List Type: allowlist | Source Type: adguard | Total: 1.8K | Targets: 1 | Unique: 1.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| DandelionSprout_AdGuardHome_Whitelist | allowlist | adguard | 285 | 245 | 86.0% |

</details>

---

### Torrent Trackers

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 519 | Targets: 10 | Unique: 311 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| pexcn Torrent Trackers | blocklist | domain_url | 84 | 77 | 91.7% |
| CF_Torrent_Trackers | blocklist | domain_url | 118 | 106 | 89.8% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 1 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 1 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 2 | 0.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 1 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 9 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 9 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1 | 0.0% |

</details>

---

### tranco

<details>
<summary>List Type: allowlist | Source Type: domain | Total: 500 | Targets: 43 | Unique: 0 | Conflicts: 519</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuardTeam_HttpsExclusions_mac | allowlist | domain | 11 | 2 | 18.2% |
| local_ai_allowlist | allowlist | domain | 24 | 4 | 16.7% |
| local_ai_blocklist | blocklist | domain | 24 | 4 | 16.7% |
| Dogino_Discord_Official | allowlist | domain | 43 | 7 | 16.3% |
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 120 | 7.2% |
| local_source_domain_allowlist | allowlist | domain | 42 | 2 | 4.8% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 3 | 3.1% |
| hufilter | blocklist | hostname | 92 | 2 | 2.2% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 6 | 1.4% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 10 | 1.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 6 | 1.2% |
| WaLLy3K | blocklist | domain | 350 | 4 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 28 | 0.8% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 27 | 0.7% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 27 | 0.7% |
| AdGuardTeam_HttpsExclusions_sensitive | allowlist | domain | 182 | 1 | 0.5% |
| YousList | blocklist | hostname | 625 | 2 | 0.3% |
| Adaway | blocklist | hostname | 6.5K | 19 | 0.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 34 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 81 | 0.2% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 35 | 0.2% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 2 | 0.1% |
| HaGeZi Encrypted DNS Servers | blocklist | domain_adguard | 3.6K | 3 | 0.1% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 6 | 0.1% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 19 | 0.1% |
| DoH_IP_blocklists | blocklist | domain_comment | 1.1K | 1 | 0.1% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 10 | 0.1% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 1 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 27 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 4 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 11 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 34 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 33 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 4 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 1 | 0.0% |
| GlobalAntiScamOrg-blocklist-domains | blocklist | domain | 11.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 1 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 6 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 14 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 31 | 0.0% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 33 | 0.0% |

</details>

---

### Ukrainian Ad Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 1.5K | Targets: 8 | Unique: 1.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| EasyList | blocklist | adguard | 70.9K | 49 | 0.1% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 35 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 26 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 11 | 0.0% |
| RPiList_specials-malware | blocklist | adguard | 871.9K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 30 | 0.0% |
| Easy Privacy | blocklist | adguard | 56.3K | 3 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | adguard | 124.3K | 2 | 0.0% |

</details>

---

### Ukrainian Privacy Filter

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 368 | Targets: 11 | Unique: 27 | Conflicts: 1</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| AdGuard Spyware Filter - Mobile | blocklist | adguard | 1.3K | 5 | 0.4% |
| Easy Privacy | blocklist | adguard | 56.3K | 164 | 0.3% |
| Easy Privacy | allowlist | adguard | 866 | 1 | 0.1% |
| GetAdmiral Domains Filter List | blocklist | adguard | 1.6K | 1 | 0.1% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 42 | 0.1% |
| AntiAdBlockFilters | blocklist | adguard | 2.8K | 1 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 2 | 0.0% |
| YousList-AdGuard | blocklist | adguard | 7.4K | 1 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 53 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 64 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 7 | 0.0% |

</details>

---

### URLHaus (Abuse.ch)

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 534 | Targets: 14 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 137 | 0.5% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 435 | 0.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 449 | 0.2% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 266 | 0.2% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 58 | 0.2% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 222 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 136 | 0.1% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 9 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 2 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 216 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 43 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 54 | 0.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 421.0K | Targets: 1 | Unique: 421.0K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | adguard_http_url | 101 | 5 | 5.0% |

</details>

---

### URLHaus_Text

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 18.7K | Targets: 24 | Unique: 12.5K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 4.7K | 12.6% |
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 2 | 4.3% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 158 | 1.6% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 3 | 1.0% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 8 | 0.9% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 148 | 0.8% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 24 | 0.6% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 83 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 427 | 0.4% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 6 | 0.3% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 65 | 0.3% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 6 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 25 | 0.2% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 3 | 0.2% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 35 | 0.2% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 2 | 0.2% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 441 | 0.2% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 9 | 0.2% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 35 | 0.2% |
| Greensnow | blocklist | ipv4 | 1.9K | 2 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 1 | 0.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 1 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 5 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 2 | 0.0% |

</details>

---

### USOM-Blocklists-ips

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 19.5K | Targets: 34 | Unique: 9.6K | Conflicts: 4</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 5 | 10.9% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 286 | 5.6% |
| Firehol_CleanTalk_Top20 | blocklist | ipv4 | 20 | 1 | 5.0% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 50 | 3.8% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 7.9K | 3.0% |
| BlockListDE_Strong | blocklist | ipv4 | 293 | 8 | 2.7% |
| Firehol_GPF_Comics | blocklist | ipv4 | 973 | 23 | 2.4% |
| BlockListDE_Brute | blocklist | ipv4 | 869 | 13 | 1.5% |
| Greensnow | blocklist | ipv4 | 1.9K | 22 | 1.2% |
| BinaryDefense_Banlist | blocklist | ipv4 | 4.1K | 46 | 1.1% |
| Rutgers_DROP | blocklist | ipv4 | 1.9K | 19 | 1.0% |
| Sentinel_Greylist | blocklist | ipv4_find | 10.2K | 89 | 0.9% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 335 | 0.9% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 148 | 0.8% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 119 | 0.6% |
| BruteforceBlocker | blocklist | ipv4_find | 1.9K | 12 | 0.6% |
| EmergingThreats_CompromisedIPs | blocklist | ipv4 | 1.9K | 12 | 0.6% |
| Firehol_SSLProxies_1d | blocklist | ipv4 | 405 | 2 | 0.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 510 | 0.5% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 59 | 0.4% |
| Firehol_CleanTalk | blocklist | ipv4 | 494 | 2 | 0.4% |
| DShield | blocklist | ipv4_range_expand | 5.1K | 19 | 0.4% |
| Firehol_level2 | blocklist | ipv4 | 18.2K | 80 | 0.4% |
| ScriptzTeam_BadIPS | blocklist | ipv4 | 2.6K | 8 | 0.3% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 50 | 0.3% |
| CINSScore_BadGuys_Army | blocklist | ipv4 | 15.0K | 48 | 0.3% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 44 | 0.2% |
| HaGeZi_DoH | blocklist | ipv4 | 1.4K | 2 | 0.1% |
| Firehol_SocksProxy_7d | blocklist | ipv4 | 2.7K | 2 | 0.1% |
| DoH_IP_blocklists | blocklist | ipv4 | 1.7K | 2 | 0.1% |
| Sefinek_Known_Bots_IP | blocklist | ipv4 | 11.5K | 4 | 0.0% |
| Sefinek_Known_Bots_IP | allowlist | ipv4 | 11.5K | 4 | 0.0% |
| Public_DNS4 | blocklist | ipv4 | 6.6K | 3 | 0.0% |
| Yoyo AdServers-IPList | blocklist | ipv4 | 8.6K | 1 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 5.0K | Targets: 17 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 2.4K | 13.1% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2.1K | 0.9% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3.9K | 0.3% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 4.0K | 0.3% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 104 | 0.1% |
| ThreatFox_Hostfile | blocklist | hostname | 25.0K | 13 | 0.1% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 80 | 0.1% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 442 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 3 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 1 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 11 | 0.0% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 1 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 14 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 166 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 96 | 0.0% |

</details>

---

### Viriback_Dump

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 5.1K | Targets: 10 | Unique: 361 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| VXVault_URLList | blocklist | ipv4_http_url | 46 | 3 | 6.5% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 4.4K | 1.7% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 286 | 1.5% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 5 | 0.0% |
| Firehol_level2 | blocklist | ipv4_cidr_expand | 18.1K | 1 | 0.0% |
| Firehol_level3 | blocklist | ipv4 | 14.5K | 3 | 0.0% |
| Firehol_level3 | blocklist | ipv4_cidr_expand | 20.6K | 4 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 13 | 0.0% |
| ThreatView_IP_HighConfidence | blocklist | ipv4 | 16.8K | 1 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 9 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 101 | Targets: 1 | Unique: 96 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| URLHaus_Text | blocklist | adguard_http_url | 421.0K | 5 | 0.0% |

</details>

---

### VXVault_URLList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 46 | Targets: 8 | Unique: 0 | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Firehol_level3 | blocklist | ipv4 | 14.5K | 46 | 0.3% |
| Viriback_Dump | blocklist | ipv4_csv_http_url_find | 5.1K | 3 | 0.1% |
| DanMeUK_TorExitNodes | blocklist | ipv4 | 1.3K | 1 | 0.1% |
| Borestad_AbuseIPDB_S100_3d | blocklist | ipv4_find | 106.8K | 1 | 0.0% |
| HaGeZi_TIF | blocklist | ipv4 | 37.4K | 5 | 0.0% |
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 23 | 0.0% |
| URLHaus_Text | blocklist | ipv4_http_url | 18.7K | 2 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 5 | 0.0% |

</details>

---

### WaLLy3K

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 350 | Targets: 31 | Unique: 0 | Conflicts: 7</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| YousList | blocklist | hostname | 625 | 9 | 1.4% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 1 | 0.8% |
| Adaway | blocklist | hostname | 6.5K | 54 | 0.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 2 | 0.7% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 18 | 0.5% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 3 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 83 | 0.4% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 1 | 0.3% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 35 | 0.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 54 | 0.2% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 20 | 0.2% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 118 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 84 | 0.1% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 171 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 123 | 0.1% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 81 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 19 | 0.1% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 17 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 1 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 2 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 4 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 12 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 36 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 7 | 0.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 2 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 2 | 0.0% |

</details>

---

### Warui_Adhosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 75.8K | Targets: 65 | Unique: 0 | Conflicts: 89</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Adaway | blocklist | hostname | 6.5K | 6.4K | 97.6% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 2.6K | 72.9% |
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| YousList | blocklist | hostname | 625 | 231 | 37.0% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 6.2K | 33.5% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 2 | 28.6% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 3.6K | 27.6% |
| WaLLy3K | blocklist | domain | 350 | 81 | 23.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 20.7K | 20.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 67 | 19.0% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 60 | 16.0% |
| hkamran80_smarttv | blocklist | domain | 294 | 45 | 15.3% |
| hufilter | blocklist | hostname | 92 | 14 | 15.2% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 185 | 11.4% |
| quidsup_notrack-malware | blocklist | domain | 125 | 14 | 11.2% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 44 | 11.0% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 9 | 9.3% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 15.2K | 7.0% |
| tranco | allowlist | domain_top | 500 | 33 | 6.6% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 990 | 6.5% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 1.8K | 5.6% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 10.8K | 5.3% |
| HaGeZi Pro | blocklist | domain | 240.7K | 11.3K | 4.7% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 3.0K | 4.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 1.4K | 3.7% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 27 | 3.7% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 25 | 3.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 8 | 2.2% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 3.2K | 1.5% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 25 | 1.5% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 876 | 1.4% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 958 | 1.2% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 41 | 1.1% |
| AdGuardTeam_HttpsExclusions_android | allowlist | domain | 97 | 1 | 1.0% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 135 | 0.9% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 127 | 0.5% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 490 | 0.4% |
| Spam404 | blocklist | domain | 8.1K | 21 | 0.3% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 1 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 7 | 0.2% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 1.1K | 0.1% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 75 | 0.1% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 360 | 0.1% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 17 | 0.1% |
| ShadowWhisperer's Dating List | blocklist | domain | 1.5K | 2 | 0.1% |
| Sinfonietta_Gambling | blocklist | hostname | 2.7K | 3 | 0.1% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 22 | 0.1% |
| HaGeZi Gambling Only Domains | blocklist | domain | 746.0K | 22 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 33 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 26 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 201 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 2 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 15 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 2 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 52 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 41 | 0.0% |
| AdGuardTeam_HttpsExclusions_banks | allowlist | domain | 4.0K | 1 | 0.0% |
| Stamparm_Blackbook | blocklist | domain_custom_csv_blackbook | 18.1K | 9 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 2 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 62 | 0.0% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 3 | 0.0% |

</details>

---

### YousList

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 625 | Targets: 32 | Unique: 0 | Conflicts: 2</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 1 | 14.3% |
| WaLLy3K | blocklist | domain | 350 | 9 | 2.6% |
| Adaway | blocklist | hostname | 6.5K | 111 | 1.7% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 198 | 1.1% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 3 | 0.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 108 | 0.8% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 26 | 0.7% |
| tranco | allowlist | domain_top | 500 | 2 | 0.4% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 231 | 0.3% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 2 | 0.3% |
| hkamran80_smarttv | blocklist | domain | 294 | 1 | 0.3% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 92 | 0.3% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 241 | 0.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 419 | 0.2% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 83 | 0.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 21 | 0.1% |
| HaGeZi Pro | blocklist | domain | 240.7K | 198 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 152 | 0.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 245 | 0.1% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 42 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 5 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 13 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 1 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 3 | 0.0% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 12 | 0.0% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 11 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 5 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 11 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 3 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 7 | 0.0% |

</details>

---

### YousList-AdGuard

<details>
<summary>List Type: blocklist | Source Type: adguard | Total: 7.4K | Targets: 7 | Unique: 7.3K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Ukrainian Privacy Filter | blocklist | adguard | 368 | 1 | 0.3% |
| Easy Privacy | blocklist | adguard | 56.3K | 10 | 0.0% |
| EasyList | blocklist | adguard | 70.9K | 11 | 0.0% |
| OISD Blocklist Big | blocklist | adguard | 218.0K | 62 | 0.0% |
| OISD Blocklist Small | blocklist | adguard | 69.7K | 20 | 0.0% |
| ph00lt0_blocklist | blocklist | adguard_domain | 37.5K | 2 | 0.0% |
| AdGuard DNS filter | blocklist | adguard | 208.5K | 39 | 0.0% |

</details>

---

### youtube_GoodbyeAds

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 97.6K | Targets: 22 | Unique: 97.2K | Conflicts: 10</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 2 | 28.6% |
| WaLLy3K | blocklist | domain | 350 | 7 | 2.0% |
| hufilter | blocklist | hostname | 92 | 1 | 1.1% |
| hkamran80_smarttv | blocklist | domain | 294 | 3 | 1.0% |
| YousList | blocklist | hostname | 625 | 5 | 0.8% |
| tranco | allowlist | domain_top | 500 | 4 | 0.8% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 50 | 0.4% |
| Adaway | blocklist | hostname | 6.5K | 28 | 0.4% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 52 | 0.3% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 2 | 0.3% |
| Yoyo Adservers-Hosts | blocklist | hostname | 3.6K | 8 | 0.2% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 4 | 0.2% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 75 | 0.1% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 74 | 0.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 8 | 0.0% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 9 | 0.0% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 9 | 0.0% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 45 | 0.0% |
| HaGeZi Pro | blocklist | domain | 240.7K | 39 | 0.0% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 6 | 0.0% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 7 | 0.0% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 39 | 0.0% |

</details>

---

### Yoyo Adservers-Hosts

<details>
<summary>List Type: blocklist | Source Type: domain | Total: 3.6K | Targets: 59 | Unique: 0 | Conflicts: 41</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| local_domain_blocklist | blocklist | domain | 7 | 5 | 71.4% |
| quidsup_notrack-annoyance | blocklist | domain | 352 | 142 | 40.3% |
| GetAdmiral Domains Filter List | blocklist | domain_adguard | 1.6K | 390 | 24.0% |
| local_miscellaneous_allowlist | allowlist | domain | 7 | 1 | 14.3% |
| bigdargon_hostsVN | blocklist | hostname | 18.6K | 2.0K | 10.8% |
| hkamran80_smarttv | blocklist | domain | 294 | 23 | 7.8% |
| quidsup_notrack-malware | blocklist | domain | 125 | 9 | 7.2% |
| tranco | allowlist | domain_top | 500 | 28 | 5.6% |
| WaLLy3K | blocklist | domain | 350 | 18 | 5.1% |
| hufilter | blocklist | hostname | 92 | 4 | 4.3% |
| YousList | blocklist | hostname | 625 | 26 | 4.2% |
| Adaway | blocklist | hostname | 6.5K | 269 | 4.1% |
| HaGeZi Apple Tracker | blocklist | domain | 97 | 4 | 4.1% |
| quidsup_notrack-tracker | blocklist | domain | 15.2K | 577 | 3.8% |
| StevenBlack_Fake_Gambling | blocklist | hostname | 101.3K | 3.5K | 3.5% |
| Warui_Adhosts | blocklist | hostname | 75.8K | 2.6K | 3.4% |
| Dan Pollock's List | blocklist | hostname | 13.1K | 426 | 3.2% |
| ShadowWhisperer_BlockLists Ads | blocklist | domain | 31.9K | 982 | 3.1% |
| HaGeZi Microsoft Tracker | blocklist | domain | 399 | 11 | 2.8% |
| OISD Blocklist Small | blocklist | domain_adguard | 69.7K | 1.6K | 2.3% |
| ph00lt0_blocklist | blocklist | domain | 37.5K | 700 | 1.9% |
| AdGuard Base filter | blocklist | domain_adguard | 707 | 13 | 1.8% |
| ShadowWhisperer_Allowlist | allowlist | domain_with_comment_suffix | 721 | 11 | 1.5% |
| HaGeZi Xiaomi Tracker | blocklist | domain | 364 | 5 | 1.4% |
| HaGeZi Pro | blocklist | domain | 240.7K | 2.9K | 1.2% |
| 1Hosts (Lite) | blocklist | domain | 203.0K | 2.4K | 1.2% |
| HaGeZi Amazon Tracker | blocklist | domain | 374 | 4 | 1.1% |
| OISD Blocklist Big | blocklist | domain_adguard | 218.0K | 2.4K | 1.1% |
| AdGuard DNS filter | blocklist | domain_adguard | 207.7K | 1.6K | 0.8% |
| Boutetnico_URL_Shorteners | blocklist | domain | 418 | 3 | 0.7% |
| Sinfonietta_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| Korlabs_UrlShortener | blocklist | domain | 499 | 2 | 0.4% |
| StevenBlack_Social | blocklist | hostname | 3.8K | 14 | 0.4% |
| ShadowWhisperer_BlockLists Malware | blocklist | domain | 27.2K | 48 | 0.2% |
| Blocklists UT1 Shortener | blocklist | domain | 4.6K | 4 | 0.1% |
| fabriziosalmi_allowlist | allowlist | domain | 1.7K | 1 | 0.1% |
| StevenBlack_Porn | blocklist | hostname | 76.8K | 71 | 0.1% |
| Frogeye-firstparty-trackers | blocklist | hostname | 15.1K | 19 | 0.1% |
| Sinfonietta_Adult | blocklist | hostname | 61.2K | 63 | 0.1% |
| ShadowWhisperer_BlockLists Scam | blocklist | domain | 6.2K | 1 | 0.0% |
| HaGeZi DNS TIF Mini | blocklist | domain_adguard | 124.3K | 57 | 0.0% |
| Maltrail_StaticTrails_Domains | blocklist | domain | 1.2M | 3 | 0.0% |
| cyberhost_malware-blocklist | blocklist | domain | 109.6K | 5 | 0.0% |
| Spam404 | blocklist | domain | 8.1K | 1 | 0.0% |
| malware-filter_phishing-filter | blocklist | hostname | 14.5K | 1 | 0.0% |
| kadantiscam | blocklist | domain | 53.4K | 9 | 0.0% |
| phishing_army | blocklist | domain | 147.8K | 1 | 0.0% |
| AdGuard CNAME Mail Trackers | blocklist | domain | 405.8K | 8 | 0.0% |
| OISD Blocklist NSFW Small | blocklist | domain_adguard | 17.8K | 8 | 0.0% |
| Blocklists UT1 Malware | blocklist | domain | 240.0K | 4 | 0.0% |
| jarelllama_Scam-Blocklist | blocklist | domain | 468.7K | 25 | 0.0% |
| AdGuard CNAME Trackers | blocklist | domain | 298.2K | 29 | 0.0% |
| ShadowWhisperer_BlockLists Adult | blocklist | domain | 218.0K | 5 | 0.0% |
| ShadowWhisperer_UrlShortener | blocklist | domain | 6.0K | 1 | 0.0% |
| DoH_VPN_Proxy_Bypass | blocklist | domain_adguard | 15.4K | 1 | 0.0% |
| youtube_GoodbyeAds | blocklist | hostname | 97.6K | 8 | 0.0% |
| Blocklists UT1 Cryptojacking | blocklist | domain | 11.5K | 3 | 0.0% |
| Maltrail_StaticTrails | blocklist | domain_custom_csv_maltrail | 1.5M | 11 | 0.0% |
| ThreatView_Domain_High-Confidence | blocklist | domain | 564.2K | 11 | 0.0% |

</details>

---

### Yoyo AdServers-IPList

<details>
<summary>List Type: blocklist | Source Type: ipv4 | Total: 8.6K | Targets: 2 | Unique: 8.6K | Conflicts: 0</summary>

**Overlap with Other Sources:**

| Target Source | List Type | Source Type | Target Count | Overlap Count | Overlap % |
|---------------|-----------|-------------|--------------|---------------|----------|
| Maltrail_StaticTrails | blocklist | ipv4_find | 260.9K | 45 | 0.0% |
| USOM-Blocklists-ips | blocklist | ipv4 | 19.5K | 1 | 0.0% |

</details>

---

## About

This overlap analysis is automatically generated by the [DNS Toolkit](https://github.com/phani-kb/dns-toolkit) to help understand relationships between different DNS sources.

**Note:** Per-source percentages are computed as (overlap_count / source_total_count) × 100. In `Overlap with Other Sources` table the displayed Overlap % is computed relative to the target (overlap_count / target_total_count) × 100.

