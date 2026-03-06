import { getHealth } from "@/api/hooks/hook";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/health")({
  component: RouteComponent,
});

function RouteComponent() {
  const { data, isLoading, error } = useQuery({
    queryKey: ["health"],
    queryFn: getHealth,
  });
  return (
    <div>
      {error ? (
        <p className="text-red-400">error</p>
      ) : isLoading ? (
        <p>loading...</p>
      ) : (
        <p>{JSON.stringify(data)}</p>
      )}
    </div>
  );
}
