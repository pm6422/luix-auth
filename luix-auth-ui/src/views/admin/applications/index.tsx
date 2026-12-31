import { useCallback, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Badge,
  Button,
  ConfirmDialog,
  CopyButton,
  DropdownMenuItem,
  getErrorMessage,
  PageHeader,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  SimpleTable,
  StatusBadge,
  type SimpleColumn,
} from "@luixtech/ui";
import {
  ArrowsClockwiseIcon,
  PencilSimpleIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";
import { toast } from "sonner";
import {
  applicationsApi,
  type Application,
  type ApplicationSecret,
} from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { RowActionsMenu } from "@/components/row-actions-menu";
import { EditApplicationDialog, TYPE_OPTIONS } from "./edit-dialog";
import { SecretDialog } from "./secret-dialog";

const NO_APPLICATIONS: Application[] = [];

function matchesApplication(application: Application, term: string): boolean {
  return [application.name, application.description, application.clientId].some(
    (value) => value?.toLowerCase().includes(term),
  );
}

function EnabledBadge({ enabled }: { enabled: boolean }) {
  return (
    <StatusBadge tone={enabled ? "emerald" : "rose"}>
      {enabled ? "Enabled" : "Disabled"}
    </StatusBadge>
  );
}

function ClientId({ value }: { value: string }) {
  return (
    <div className="flex items-center gap-1">
      <code className="max-w-[180px] truncate font-mono text-xs">{value}</code>
      <CopyButton value={value} label="Copy client ID" />
    </div>
  );
}

export function ApplicationManagement() {
  const { formatTime } = useAuth();
  const [secret, setSecret] = useState<ApplicationSecret | null>(null);
  const [typeFilter, setTypeFilter] = useState("ALL");
  const {
    data: applications = NO_APPLICATIONS,
    isLoading,
    isFetching,
    error,
    refetch,
  } = useQuery({ queryKey: ["applications"], queryFn: applicationsApi.list });

  const refresh = useCallback(async () => {
    const result = await refetch();
    if (result.error) toast.error(getErrorMessage(result.error));
  }, [refetch]);

  const rotateSecret = useCallback(async (id: string) => {
    try {
      setSecret(await applicationsApi.rotateSecret(id));
    } catch (err) {
      toast.error(getErrorMessage(err));
    }
  }, []);

  const deleteApplication = useCallback(
    async (id: string) => {
      try {
        await applicationsApi.delete(id);
        toast.success("Application deleted");
        void refresh();
      } catch (err) {
        toast.error(getErrorMessage(err));
      }
    },
    [refresh],
  );

  const renderActions = useCallback(
    (application: Application) => (
      <RowActionsMenu name={application.name}>
        {(close) => (
          <>
            <EditApplicationDialog
              application={application}
              onSaved={() => {
                close();
                void refresh();
              }}
            >
              <DropdownMenuItem
                onSelect={(e) => e.preventDefault()}
                className="gap-2 text-xs"
              >
                <PencilSimpleIcon size={14} /> Edit Application
              </DropdownMenuItem>
            </EditApplicationDialog>
            {application.type !== "SPA" && (
              <ConfirmDialog
                title="Replace Secret"
                message={`The current secret of ${application.name} stops working immediately.`}
                onClickYes={async () => {
                  await rotateSecret(application.id);
                  close();
                }}
                variant="warning"
                confirmText="Replace"
              >
                <DropdownMenuItem
                  onSelect={(e) => e.preventDefault()}
                  className="gap-2 text-xs"
                >
                  <ArrowsClockwiseIcon weight="regular" size={14} />
                  Replace Secret
                </DropdownMenuItem>
              </ConfirmDialog>
            )}
            <ConfirmDialog
              title="Delete Application"
              message={`Nobody can sign in to ${application.name} any more.`}
              onClickYes={async () => {
                await deleteApplication(application.id);
                close();
              }}
              variant="destructive"
              confirmText="Delete"
            >
              <DropdownMenuItem
                onSelect={(e) => e.preventDefault()}
                className="gap-2 text-xs text-destructive focus:text-destructive"
              >
                <TrashIcon size={14} /> Delete Application
              </DropdownMenuItem>
            </ConfirmDialog>
          </>
        )}
      </RowActionsMenu>
    ),
    [deleteApplication, refresh, rotateSecret],
  );

  const columns = useMemo<SimpleColumn<Application>[]>(
    () => [
      {
        key: "name",
        header: "Application",
        sortValue: (application) => application.name,
        cell: (application) => (
          <div className="flex max-w-[280px] min-w-[160px] flex-col">
            <span className="truncate text-sm font-semibold">
              {application.name}
            </span>
            <span className="truncate text-xs text-muted-foreground">
              {application.description}
            </span>
          </div>
        ),
      },
      {
        key: "type",
        header: "Type",
        sortValue: (application) => application.type,
        cell: (application) => (
          <StatusBadge tone="neutral">{application.type}</StatusBadge>
        ),
      },
      {
        key: "clientId",
        header: "Client ID",
        sortValue: (application) => application.clientId,
        cell: (application) => <ClientId value={application.clientId} />,
      },
      {
        key: "createdAt",
        header: "Created At",
        sortValue: (application) => application.createdAt,
        cell: (application) => (
          <span className="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
            {formatTime(application.createdAt)}
          </span>
        ),
      },
      {
        key: "enabled",
        header: "Status",
        sortValue: (application) => String(application.enabled),
        cell: (application) => <EnabledBadge enabled={application.enabled} />,
      },
      {
        key: "actions",
        header: "Actions",
        align: "right",
        cell: renderActions,
      },
    ],
    [formatTime, renderActions],
  );

  const filtered = useMemo(
    () =>
      typeFilter === "ALL"
        ? applications
        : applications.filter(({ type }) => type === typeFilter),
    [applications, typeFilter],
  );

  return (
    <>
      <div className="space-y-4">
        <PageHeader
          title="Applications"
          description="Applications that sign in their users with Luix Auth, or call APIs with its tokens."
          badge={
            applications.length > 0 && (
              <Badge variant="outline" className="font-bold tabular-nums">
                {applications.length}
              </Badge>
            )
          }
          actions={
            <EditApplicationDialog
              onSaved={() => void refresh()}
              onCreated={setSecret}
            >
              <Button size="sm" className="h-8 text-xs">
                <PlusIcon weight="regular" size={16} />
                Add Application
              </Button>
            </EditApplicationDialog>
          }
        />
        <SimpleTable
          data={filtered}
          columns={columns}
          rowKey={(application) => application.id}
          loading={isLoading}
          searchMatcher={matchesApplication}
          searchPlaceholder="Search applications..."
          onRefresh={() => void refresh()}
          refreshing={isFetching}
          emptyText={
            error ? getErrorMessage(error) : "No applications found."
          }
          filters={
            <Select value={typeFilter} onValueChange={setTypeFilter}>
              <SelectTrigger
                aria-label="Type"
                className="h-8 w-auto min-w-[140px] text-xs"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="ALL">All Types</SelectItem>
                {TYPE_OPTIONS.map(({ label, value }) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          }
          renderMobileCard={(application) => (
            <div className="space-y-2">
              <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                  <div className="truncate text-sm font-semibold">
                    {application.name}
                  </div>
                  <div className="truncate text-xs text-muted-foreground">
                    {application.description}
                  </div>
                </div>
                {renderActions(application)}
              </div>
              <ClientId value={application.clientId} />
              <div className="flex items-center gap-2">
                <StatusBadge tone="neutral">{application.type}</StatusBadge>
                <EnabledBadge enabled={application.enabled} />
                <span className="ml-auto text-[11px] text-muted-foreground tabular-nums">
                  {formatTime(application.createdAt)}
                </span>
              </div>
            </div>
          )}
        />
      </div>
      <SecretDialog secret={secret} onClose={() => setSecret(null)} />
    </>
  );
}
