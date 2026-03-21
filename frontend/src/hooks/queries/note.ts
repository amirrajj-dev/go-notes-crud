import { useQuery } from "@tanstack/react-query"
import { api } from "../../api/api.helper"
import { queryConfig } from "../../utils/queryConfig"

export const useNote = (noteId : string)=>{
    return useQuery({
        queryKey :["notes" , noteId],
        queryFn : ()=>api.getNote(noteId),
        ...queryConfig.default
    })
}