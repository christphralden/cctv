import { useLogin } from "@/features/auth/hooks/use-login";
import { LoginPanel } from "@/ui/login-panel";
import { AuthLayout } from "@/ui/templates/auth-layout";

export default function Login() {
  const { password, setPassword, error, pending, submit } = useLogin();
  return (
    <AuthLayout>
      <LoginPanel
        password={password}
        onPasswordChange={setPassword}
        onSubmit={submit}
        error={error}
        pending={pending}
      />
    </AuthLayout>
  );
}
