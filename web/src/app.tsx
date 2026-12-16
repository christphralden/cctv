import {
  Navigate,
  Outlet,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router";
import { useLogout } from "@/features/auth/hooks/use-logout";
import { useSession } from "@/features/auth/hooks/use-session";
import { useClock } from "@/features/cameras/hooks/use-clock";
import Grid from "@/pages/grid";
import Login from "@/pages/login";
import Single from "@/pages/single";
import { Navbar } from "@/ui/navbar";
import { AppShell } from "@/ui/templates/app-shell";

function RequireAuth() {
  const { status, unauthorized } = useSession();
  const signOut = useLogout();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const clock = useClock();
  if (status === "pending") return null;
  if (unauthorized) return <Navigate to="/login" replace />;
  return (
    <AppShell
      header={
        <Navbar
          clock={clock}
          camerasHref="/"
          camerasActive={pathname === "/" || pathname.startsWith("/cameras")}
          onNavigateCameras={() => navigate("/")}
          onSignOut={signOut}
        />
      }
    >
      <Outlet />
    </AppShell>
  );
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route element={<RequireAuth />}>
        <Route path="/" element={<Grid />} />
        <Route path="/cameras/:id" element={<Single />} />
      </Route>
    </Routes>
  );
}
