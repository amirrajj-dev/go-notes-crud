import { useMutation } from "@tanstack/react-query";
import { api } from "../../api/api.helper";
import type { LoginRequest } from "../../types/user.type";
import { toast } from "sonner";
import queryClient from "../../utils/queryClient";
import type { AxiosError } from "axios";
import type { ErrorResponse } from "../../types/api.type";

export const useLogin = () => {
  return useMutation({
    mutationFn: (data: LoginRequest) => api.login(data),
    onSuccess: () => {
      toast.success("logged in successfully");
      queryClient.invalidateQueries({ queryKey: ["me"] });
    },
    onError: (error : AxiosError) => {
      toast.error(
        `login failed : ${(error.response?.data as ErrorResponse).error  || error.message || "something goes wrong"}`,
      );
    },
  });
};
