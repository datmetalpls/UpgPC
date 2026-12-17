$ErrorActionPreference = 'Stop'
$result = @{}
$queries = [ordered]@{ system='Win32_ComputerSystem'; product='Win32_ComputerSystemProduct'; enclosure='Win32_SystemEnclosure'; cpu='Win32_Processor'; board='Win32_BaseBoard'; bios='Win32_BIOS'; memory='Win32_PhysicalMemory'; array='Win32_PhysicalMemoryArray'; gpu='Win32_VideoController'; disks='Win32_DiskDrive'; os='Win32_OperatingSystem'; battery='Win32_Battery'; pnp='Win32_PnPEntity' }
foreach ($name in $queries.Keys) { $sw=[Diagnostics.Stopwatch]::StartNew(); try { $result[$name] = @{ ok=$true; data=@(Get-CimInstance -ClassName $queries[$name] | Select-Object * -ExcludeProperty CimClass,CimInstanceProperties,CimSystemProperties) } } catch { $result[$name] = @{ ok=$false; error=$_.Exception.Message } }; $result[$name].duration_ms=$sw.ElapsedMilliseconds }
if ($result["bios"].ok) { foreach ($bios in $result["bios"].data) { if ($bios.ReleaseDate -is [datetime]) { $bios.ReleaseDate=$bios.ReleaseDate.ToString("yyyy-MM-dd") } } }
foreach ($q in @(@('physicaldisk','root/Microsoft/Windows/Storage','MSFT_PhysicalDisk'),@('battery_static','root/wmi','BatteryStaticData'),@('battery_full','root/wmi','BatteryFullChargedCapacity'),@('tpm','root/cimv2/Security/MicrosoftTpm','Win32_Tpm'))) { $sw=[Diagnostics.Stopwatch]::StartNew(); try { $result[$q[0]]=@{ok=$true; data=@(Get-CimInstance -Namespace $q[1] -ClassName $q[2] | Select-Object * -ExcludeProperty CimClass,CimInstanceProperties,CimSystemProperties)} } catch { $result[$q[0]]=@{ok=$false;error=$_.Exception.Message} }; $result[$q[0]].duration_ms=$sw.ElapsedMilliseconds }
$sw=[Diagnostics.Stopwatch]::StartNew()
try { $result['secureboot']=@{ok=$true;data=@(@{enabled=(Confirm-SecureBootUEFI)})} } catch { try { $v=(Get-ItemProperty -Path 'HKLM:\SYSTEM\CurrentControlSet\Control\SecureBoot\State' -Name UEFISecureBootEnabled).UEFISecureBootEnabled; $result['secureboot']=@{ok=$true;data=@(@{enabled=([bool]$v)})} } catch { $result['secureboot']=@{ok=$false;error=$_.Exception.Message} } }
$result['secureboot'].duration_ms=$sw.ElapsedMilliseconds
$sw=[Diagnostics.Stopwatch]::StartNew()
try { $base='HKLM:\SYSTEM\ControlSet001\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}'; $items=@(Get-ChildItem -Path $base -Name | Where-Object { $_ -match '^\d{4}$' } | ForEach-Object { try { Get-ItemProperty -LiteralPath (Join-Path $base $_) -ErrorAction Stop | Select-Object DriverDesc,HardwareInformation.qwMemorySize,HardwareInformation.MemorySize } catch {} }); $result['vram']=@{ok=$true;data=$items} } catch { $result['vram']=@{ok=$false;error=$_.Exception.Message} }
$result['vram'].duration_ms=$sw.ElapsedMilliseconds
$sw=[Diagnostics.Stopwatch]::StartNew()
try { $logical=Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='$($env:SystemDrive)'"; $partitions=@($logical | Get-CimAssociatedInstance -Association Win32_LogicalDiskToPartition); $systemDisks=@($partitions | Get-CimAssociatedInstance -Association Win32_DiskDriveToDiskPartition | Select-Object Index,DeviceID); $result['systemdisk']=@{ok=$true;data=$systemDisks} } catch { $result['systemdisk']=@{ok=$false;error=$_.Exception.Message} }
$result['systemdisk'].duration_ms=$sw.ElapsedMilliseconds
$result | ConvertTo-Json -Depth 8 -Compress

