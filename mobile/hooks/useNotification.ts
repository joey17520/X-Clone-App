import { useApiClient } from "@/utils/api";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

export const useNotification = () => {
  const api = useApiClient();
  const queryCLient = useQueryClient();

  const {
    data: notificationData,
    isLoading,
    error,
    refetch,
    isRefetching,
  } = useQuery({
    queryKey: ["notification"],
    queryFn: () => api.get("/notification"),
    select: (res) => res.data,
  });

  const deleteNotificationMutation = useMutation({
    mutationFn: (notificationId: string) => api.delete(`/notification/${notificationId}`),
    onSuccess: () => queryCLient.invalidateQueries({ queryKey: ["notification"] }),
  });

  const deleteNotification = (notificationId: string) => {
    deleteNotificationMutation.mutate(notificationId);
  };

  return {
    notifications: notificationData || [],
    isLoading,
    error,
    refetch,
    isRefetching,
    deleteNotification,
    isDeletingNotification: deleteNotificationMutation,
  };
};
