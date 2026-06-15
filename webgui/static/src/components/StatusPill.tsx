interface StatusPillProps {
  label: string;
  active: boolean;
}

export const StatusPill = ({ label, active }: StatusPillProps) => {
  return (
    <div
      className={`flex-1 flex items-center justify-center gap-2 py-2.5 rounded-full border transition-all ${
        active
          ? "bg-success/10 border-success/30"
          : "bg-destructive/10 border-destructive/30"
      }`}
    >
      <div
        className={`w-2.5 h-2.5 rounded-full ${
          active ? "bg-success" : "bg-destructive"
        }`}
      />
      <span className="text-xs font-medium text-foreground">{label}</span>
    </div>
  );
};
