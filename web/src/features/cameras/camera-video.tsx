import type { Camera } from "@/lib/api";
import { useStream } from "./hooks/use-stream";

/** Container: mounts the go2rtc player and reports playback state to a render prop. */
export function CameraVideo({
  camera,
  children,
}: {
  camera: Camera;
  children: (r: {
    video: React.ReactNode;
    state: ReturnType<typeof useStream>["state"];
  }) => React.ReactNode;
}) {
  const { host, state } = useStream(camera.id, camera.status);
  return (
    <>
      {children({
        video: <div ref={host} className="stream-host h-full w-full" />,
        state,
      })}
    </>
  );
}
