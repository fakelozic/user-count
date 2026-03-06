import api from "@/lib/api";

export const getFds = async () => {
  const { data } = await api.get("/v1/fd");
  return data;
};

export const register = async (data: unknown) => {
  const res = await api.post("/v1/register", data);
  console.log(res);
};

export const login = async (data: unknown) => {
  const res = await api.post("/v1/login", data);
  console.log(res);
};

export const logout = async () => {
  await api.post("/v1/login");
  window.location.href = "/login";
};

export const getHealth = async () => {
  const { data } = await api.get("/v1/health/8989/edit/9090");
  return data;
};
