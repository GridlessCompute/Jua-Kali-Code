import { useState, useEffect } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card } from "@/components/ui/card";
import { toast } from "sonner";
import { StatusPill } from "@/components/StatusPill";
import { SegmentedControl } from "@/components/SegmentedControl";
import { BottomSheet } from "@/components/BottomSheet";
import { EnergyTable } from "@/components/EnergyTable";
import { EnergyChart } from "@/components/EnergyChart";
import { HashrateChart } from "@/components/HashrateChart";









const Index = () => {
  const [poolUrl, setPoolUrl] = useState("");
  const [wallet, setWallet] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState({ internal: true, hardware: true, network: false });
  const [energyView, setEnergyView] = useState("24h");
  const [energy24h, setEnergy24h] = useState([]);
  const [energy7d, setEnergy7d] = useState([]);
  const [currentHourWatts, setCurrentHourWatts] = useState([]);
  const [restartState, setRestartState] = useState<"idle" | "restarting" | "done">("idle");
  const [showSheet, setShowSheet] = useState(false);
  const [batteryType, setBatteryType] = useState<"Lead Acid" | "LiFePo">("LiFePo");
  const [minimumVoltage, setMinimumVoltage] = useState(12.0);
  const [maximumVoltage, setMaximumVoltage] = useState(14.0);

  const isOnline = status.internal && status.hardware && status.network;

  useEffect(() => {
    const fetchStatus = () => {
      fetch("/status")
        .then((res) => res.json())
        .then((data) => {
          setStatus(data);
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch status from server");
        });
    };

    const fetchPoolSettings = () => {
      fetch("/miner/pool")
        .then((res) => res.json())
        .then((data) => {
          if (data.URL === "") {
            setPoolUrl("stratum+tcp://ocean.xyz");
            setWallet("");
            setPassword("x");
          } else {
            setPoolUrl(data.URL);
            setWallet(data.Worker);
            setPassword(data.Password);
          }
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch pool settings from server");
        });
    };

    const fetchEnergyDay = () => {
      fetch("/metrics/power/day")
        .then((res) => res.json())
        .then((data) => {
          if (Array.isArray(data)) {
            const parsedData = data
              .map((item) => {
                const timeInt = parseInt(item.time);
                if (isNaN(timeInt)) {
                  return null; // Filter out entries with NaN time
                }
                return {
                  ...item,
                  time: `${timeInt}h`,
                };
              })
              .filter(Boolean); // Remove null entries
            setEnergy24h(parsedData);
          } else {
            setEnergy24h([]);
          }
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch 24h energy data from server");
        });
    };

    const fetchEnergyMonth = () => {
      fetch("/metrics/power/month")
        .then((res) => res.json())
        .then((data) => {
          if (Array.isArray(data)) {
            const parsedData = data
              .map((item) => {
                const dateInt = parseInt(item.date);
                const timeInt = parseInt(item.time);

                if (item.date && !isNaN(dateInt)) {
                  return { ...item, date: `${dateInt}h` };
                }
                if (item.time && !isNaN(timeInt)) {
                  return { ...item, time: `${timeInt}h` };
                }
                return null; // Filter out entries with NaN labels
              })
              .filter(Boolean); // Remove null entries
            setEnergy7d(parsedData);
          } else {
            setEnergy7d([]);
          }
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch 7d energy data from server");
        });
    };

    const fetchCurrentHourWatts = () => {
      fetch("/metrics/power/current_hour_watts")
        .then((res) => res.json())
        .then((data) => {
          setCurrentHourWatts(Array.isArray(data) ? data : []);
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch current hour watt data from server");
        });
    };

    const fetchBatteryConfig = () => {
      fetch("/battery")
        .then((res) => res.json())
        .then((data) => {
          if (data.type) {
            setBatteryType(data.type);
          }
          if (data.minimum_voltage) {
            setMinimumVoltage(data.minimum_voltage);
          }
          if (data.maximum_voltage) {
            setMaximumVoltage(data.maximum_voltage);
          }
        })
        .catch((error) => {
          console.error("Error:", error);
          toast.error("Failed to fetch battery config from server");
        });
    };

    fetchStatus();
    fetchPoolSettings();
    fetchEnergyDay();
    fetchEnergyMonth();
    fetchBatteryConfig(); // Call new fetch function
    fetchCurrentHourWatts(); // Call new fetch function
    const interval = setInterval(fetchStatus, 30000);
    const energyDayInterval = setInterval(fetchEnergyDay, 60000); // Fetch every minute
    const energyMonthInterval = setInterval(fetchEnergyMonth, 3600000); // Fetch every hour
    const currentHourWattsInterval = setInterval(fetchCurrentHourWatts, 5000); // Fetch every 5 seconds

    return () => {
      clearInterval(interval);
      clearInterval(energyDayInterval);
      clearInterval(energyMonthInterval);
      clearInterval(currentHourWattsInterval); // Clear new interval
    };
  }, []);

  const saveBatterySettings = () => {
    fetch("/battery", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        type: batteryType,
        minimum_voltage: Number(minimumVoltage),
        maximum_voltage: Number(maximumVoltage),
      }),
    })
      .then((res) => {
        if (!res.ok) {
          throw new Error("Failed to update battery settings");
        }
        toast.success("Battery settings saved");
      })
      .catch((error) => {
        console.error("Error:", error);
        toast.error("Failed to update battery settings");
      });
  };

  const saveSettings = () => {
    toast.success("Settings saved");

    fetch("/miner/pool", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ URL: poolUrl, Worker: wallet, Password: password }),
    })
      .then((res) => res.json())
      .then((data) => {
        console.log(data);
      })
      .catch((error) => {
        console.error("Error:", error);
        toast.error("Failed to save settings to server");
      });
  };

  const restartServices = () => {
    setRestartState("restarting");
    setShowSheet(true);

    fetch("/status", {
      method: "POST",
    })
      .then((res) => {
        if (!res.ok) {
          throw new Error("Failed to restart services");
        }
        setRestartState("done");
        setTimeout(() => {
          setShowSheet(false);
          setRestartState("idle");
        }, 1400);
      })
      .catch((error) => {
        console.error("Error:", error);
        toast.error("Failed to restart services");
        setRestartState("idle");
        setShowSheet(false);
      });
  };

  return (
    <div className="min-h-screen bg-background pb-8">
      {/* Header */}
      <div className="sticky top-0 z-30 bg-background/80 backdrop-blur-lg border-b border-border">
        <div className="max-w-2xl mx-auto px-4 h-14 flex items-center justify-between">
          <h1 className="text-lg font-bold">JuaKali</h1>
          <div className="flex items-center gap-2">
            <div className={`w-2.5 h-2.5 rounded-full ${isOnline ? "bg-success" : "bg-destructive"}`} />
            <span className="text-xs text-muted-foreground">{isOnline ? "Online" : "Offline"}</span>
          </div>
        </div>
      </div>

      <div className="max-w-2xl mx-auto px-4 space-y-4 mt-4">
        {/* Battery Settings */}
        <Card className="p-4 shadow-card rounded-2xl space-y-4">
          <h2 className="text-base font-semibold">Battery Settings</h2>
          <div className="space-y-3">
            <div>
              <Label className="text-sm font-medium">Battery Type</Label>
              <SegmentedControl
                options={[
                  { label: "Lead Acid", value: "Lead Acid" },
                  { label: "LiFePo", value: "LiFePo" }
                ]}
                value={batteryType}
                onChange={setBatteryType}
              />
            </div>
            <div>
              <Label htmlFor="minimum_voltage" className="text-sm font-medium">Minimum battery voltage threshold</Label>
              <Input
                id="minimum_voltage"
                type="number"
                step="0.1"
                value={minimumVoltage}
                onChange={(e) => setMinimumVoltage(Number(e.target.value))}
                placeholder="e.g., 12.0"
                className="mt-1.5 h-12 rounded-xl"
              />
            </div>
            <div>
              <Label htmlFor="maximum_voltage" className="text-sm font-medium">Maximum battery voltage threshold</Label>
              <Input
                id="maximum_voltage"
                type="number"
                step="0.1"
                value={maximumVoltage}
                onChange={(e) => setMaximumVoltage(Number(e.target.value))}
                placeholder="e.g., 14.0"
                className="mt-1.5 h-12 rounded-xl"
              />
            </div>
          </div>
          <Button onClick={saveBatterySettings} className="w-full h-12 rounded-xl font-semibold">
            Save Battery Settings
          </Button>
        </Card>

        {/* Administration */}
        <Card className="p-4 shadow-card rounded-2xl space-y-4">
          <h2 className="text-base font-semibold">Administration</h2>
          
          <div className="space-y-3">
            <div>
              <Label htmlFor="pool" className="text-sm font-medium">Mining Pool</Label>
              <Input
                id="pool"
                value={poolUrl}
                onChange={(e) => setPoolUrl(e.target.value)}
                placeholder="stratum+tcp://ocean.xyz"
                className="mt-1.5 h-12 rounded-xl"
              />
            </div>
            
            <div>
              <Label htmlFor="wallet" className="text-sm font-medium">Bitcoin Wallet</Label>
              <Input
                id="wallet"
                value={wallet}
                onChange={(e) => setWallet(e.target.value)}
                placeholder="Paste or scan address"
                className="mt-1.5 h-12 rounded-xl"
              />
              <div className="mt-1.5 flex items-center gap-2 text-xs">
                <span className="text-muted-foreground">Need a wallet?</span>
                <a href="https://bluewallet.io" target="_blank" rel="noopener noreferrer" className="text-primary hover:underline">
                  Get BlueWallet
                </a>
              </div>
            </div>
            
            <div>
              <Label htmlFor="worker" className="text-sm font-medium">Worker (auto)</Label>
              <Input
                id="worker"
                value={wallet}
                disabled
                className="mt-1.5 h-12 rounded-xl bg-muted"
              />
            </div>
            
            <div>
              <Label htmlFor="password" className="text-sm font-medium">Password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="x"
                className="mt-1.5 h-12 rounded-xl"
              />
            </div>
          </div>

          <Button onClick={saveSettings} className="w-full h-12 rounded-xl font-semibold">
            Save Settings
          </Button>
        </Card>

        {/* Dashboard */}
        <Card className="p-4 shadow-card rounded-2xl space-y-4">
          <h2 className="text-base font-semibold">Dashboard</h2>

          {/* System Status */}
          <div>
            <h3 className="text-sm font-medium mb-3">System Status</h3>
            <div className="flex gap-2">
              <StatusPill label="Internal" active={status.internal} />
              <StatusPill label="Hardware" active={status.hardware} />
              <StatusPill label="Network" active={status.network} />
            </div>
          </div>

          <div className="h-px bg-border" />

          {/* Energy */}
          <div>
            <h3 className="text-sm font-medium mb-3">Energy (Last 24 Hours)</h3>
            <EnergyTable data={energy24h} maxKwh={2.0} timeLabel="Time" />
            <EnergyChart data={currentHourWatts} xKey="time" />
          </div>


        </Card>

        {/* Advanced */}
        <Card className="p-4 shadow-card rounded-2xl space-y-4">
          <h2 className="text-base font-semibold">Advanced</h2>
          <p className="text-xs text-warning">This section is for advanced users.</p>
          
          <div className="space-y-2">
            <Button
              variant="outline"
              className="w-full h-12 rounded-xl font-semibold bg-accent text-accent-foreground hover:bg-accent/90"
              onClick={() => window.open(`http://${window.location.hostname}:81`, "_blank")}
            >
              Open Control Board
            </Button>
            <Button
              onClick={restartServices}
              disabled={restartState === "restarting"}
              className="w-full h-12 rounded-xl font-semibold"
            >
              {restartState === "restarting" ? "Restarting…" : restartState === "done" ? "Restarted" : "Restart Services"}
            </Button>
          </div>
        </Card>

        <p className="text-center text-xs text-muted-foreground mt-6">
          © 2025 JuaKali — No Grid. No Problem.
        </p>
      </div>

      <BottomSheet visible={showSheet} onClose={() => setShowSheet(false)}>
        <h3 className="text-base font-semibold">
          {restartState === "restarting" ? "Restarting services…" : "Restart complete"}
        </h3>
        <p className="text-xs text-muted-foreground mt-1">
          This may take a few seconds.
        </p>
      </BottomSheet>
    </div>
  );
};

export default Index;