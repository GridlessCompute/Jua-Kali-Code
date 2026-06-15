interface EnergyData {
  time?: string;
  date?: string;
  value: number;
}

interface EnergyTableProps {
  data: EnergyData[];
  maxKwh: number;
  timeLabel: string;
}

export const EnergyTable = ({ data, maxKwh, timeLabel }: EnergyTableProps) => {
  return (
    <div className="mt-4 space-y-2">
      {data.map((row, idx) => (
        <div key={idx} className="flex items-center gap-3 text-sm">
          <span className="w-16 text-muted-foreground">
            {row.time || row.date}
          </span>
          <span className="w-20 text-right font-medium">
            {typeof row.value === "number" ? row.value.toFixed(1) + " KWh" : "N/A"}
          </span>
          <div className="flex-1 bg-muted rounded-full h-2 overflow-hidden">
            <div
              className="h-full bg-primary rounded-full transition-all"
              style={{ width: `${(row.value / maxKwh) * 100}%` }}
            />
          </div>

        </div>
      ))}
    </div>
  );
};
