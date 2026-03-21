import { useQuery } from "@tanstack/react-query"
import { api } from "../../api/api.helper"
import { queryConfig } from "../../utils/queryConfig"

export const useNotes = ()=>{
    return useQuery({
        queryKey : ["notes"],
        queryFn : ()=>api.getAllNotes(),
        ...queryConfig.default
    })
}