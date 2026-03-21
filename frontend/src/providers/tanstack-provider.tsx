import { QueryClientProvider } from "@tanstack/react-query";
import queryClient from "../utils/queryClient";

const TanstackQueyProvider = ({ children }: { children: React.ReactNode }) => {
  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
};


export default TanstackQueyProvider;