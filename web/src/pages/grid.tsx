import { useNavigate } from "react-router";
import { CameraVideo } from "@/features/cameras/camera-video";
import { camId } from "@/features/cameras/format";
import { cameraPath } from "@/features/cameras/hooks/use-camera-nav";
import { useCameras } from "@/features/cameras/hooks/use-cameras";
import { useClock } from "@/features/cameras/hooks/use-clock";
import { RefreshButton } from "@/features/cameras/refresh-button";
import { CameraGrid } from "@/ui/camera/camera-grid";
import { CameraTile } from "@/ui/camera/camera-tile";
import { Toolbar } from "@/ui/toolbar";

export default function Grid() {
  const { cameras } = useCameras();
  const clock = useClock();
  const navigate = useNavigate();
  return (
    <>
      <Toolbar right={<RefreshButton />} />
      <CameraGrid>
        {cameras.map((c, i) => (
          <CameraVideo key={c.id} camera={c}>
            {({ video, state }) => (
              <CameraTile
                name={c.name}
                camId={camId(i)}
                status={state}
                timecode={state === "online" ? clock : "--:--:--"}
                href={cameraPath(c.id)}
                error={c.lastError}
                onOpen={() => navigate(cameraPath(c.id))}
                video={video}
              />
            )}
          </CameraVideo>
        ))}
      </CameraGrid>
    </>
  );
}
