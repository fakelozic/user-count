import { useQuery } from "@tanstack/react-query";
import { createFileRoute, Link } from "@tanstack/react-router";
import { getFds } from "../api/hooks/hook";
import { RegisterForm } from "@/components/register-form";
import { LoginForm } from "@/components/login-form";

type Fd = {
  id: number;
  content: string;
};

export const Route = createFileRoute("/")({
  component: RouteComponent,
});

function RouteComponent() {
  const { data, isLoading, error } = useQuery({
    queryKey: ["fds"],
    queryFn: getFds,
  });
  return (
    <>
      <div className="mx-auto w-fit my-30">
        <RegisterForm />
        <LoginForm />
      </div>
      <div>
        <Link to="/health">Health</Link>
        {error ? (
          <p className="text-red-400">error</p>
        ) : isLoading ? (
          <p>loading...</p>
        ) : (
          data.map((fd: Fd) => <p key={fd.id}>{fd.content}</p>)
        )}
      </div>
    </>
  );
}
