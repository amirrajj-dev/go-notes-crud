import { useQuery } from "@tanstack/react-query"
import { api } from "../../api/api.helper"
import { queryConfig } from "../../utils/queryConfig"

export const useGetMe = ()=>{
    return useQuery({
        queryKey : ["me"],
        queryFn : ()=>api.getMe(),
        ...queryConfig.default
    })
}