import { useQuery } from "@tanstack/react-query";
import { getCameras } from "@/lib/api";

export const camerasKey = ["cameras"] as const;

export function useCameras() {
  const {
    data: cameras = [],
    status,
    fetchStatus,
    refetch,
  } = useQuery({
    queryKey: camerasKey,
    queryFn: getCameras,
    refetchInterval: 60_000,
  });
  return {
    cameras,
    status,
    fetchStatus,
    refetch,
  };
}

export function useCamera(id: string | undefined) {
  const { cameras, status } = useCameras();
  const index = cameras.findIndex((c) => c.id === id);
  return {
    cameras,
    index,
    camera: cameras[index],
    status,
    unknown: status === "success" && cameras.length > 0 && index < 0,
  };
}
