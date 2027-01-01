import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

type Props = React.InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  name: string;
  error?: string;
};

export function Field({ label, error, ...input }: Props) {
  const errorId = `${input.name}-error`;
  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={input.name}>{label}</Label>
      <Input {...input} id={input.name} aria-invalid={!!error} aria-describedby={error ? errorId : undefined} />
      {error && (
        <span id={errorId} className="text-sm text-destructive">
          {error}
        </span>
      )}
    </div>
  );
}
