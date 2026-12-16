import type { FormEvent } from "react";
import { Input } from "@/ui/atoms/input";
import { MonoLabel } from "@/ui/atoms/mono-label";
import { Button } from "@/ui/atoms/button";

type Props = {
  password: string;
  onPasswordChange: (value: string) => void;
  onSubmit: () => void;
  error: boolean;
  pending: boolean;
};

export function LoginPanel({
  password,
  onPasswordChange,
  onSubmit,
  error,
  pending,
}: Props) {
  const handle = (e: FormEvent) => {
    e.preventDefault();
    onSubmit();
  };
  return (
    <form
      onSubmit={handle}
      className="flex flex-col gap-4 rounded border border-border bg-white/[0.03] p-6 shadow-glass-inset backdrop-blur-sm"
    >
      <MonoLabel className="text-[15px] font-semibold text-foreground">
        Welcome
      </MonoLabel>
      <Input
        type="password"
        autoFocus
        placeholder="Password"
        aria-label="Password"
        value={password}
        onChange={(e) => onPasswordChange(e.target.value)}
      />
      <Button type="submit" disabled={pending}>
        Sign in
      </Button>
      {error && (
        <p role="alert" className="text-[13px] text-destructive">
          Wrong password
        </p>
      )}
    </form>
  );
}
