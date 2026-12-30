type Props = React.InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  name: string;
  error?: string;
};

export function Field({ label, error, ...input }: Props) {
  const errorId = `${input.name}-error`;
  return (
    <label className="flex flex-col gap-1 text-sm font-semibold">
      {label}
      <input
        {...input}
        aria-invalid={!!error}
        aria-describedby={error ? errorId : undefined}
        className="rounded-lg border border-neutral-400 bg-transparent px-3 py-2 text-base font-normal aria-invalid:border-red-600"
      />
      {error && (
        <span id={errorId} className="font-normal text-red-700 dark:text-red-400">
          {error}
        </span>
      )}
    </label>
  );
}
