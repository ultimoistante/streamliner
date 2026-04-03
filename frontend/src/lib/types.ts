export interface Source {
    id: number;
    name: string;
    url: string;
    file_path?: string;
    user_agent: string;
    refresh_interval_hours: number;
    refresh_cron: string;
    last_refreshed_at: string | null;
    next_refresh_at: string | null;
    stream_count: number;
    created_at: string;
    updated_at: string;
}

export interface Stream {
    id: number;
    source_id: number;
    name: string;
    url: string;
    group: string;
    logo: string;
    tvg_id: string;
    tvg_name: string;
    created_at: string;
    source?: Source;
}

export interface Channel {
    id: number;
    name: string;
    number: number;
    logo: string;
    group: string;
    tvg_id: string;
    stream_id: number | null;
    stream?: Stream;
    sort_order: number;
    created_at: string;
    updated_at: string;
}

export interface StreamsResponse {
    data: Stream[];
    total: number;
    page: number;
    limit: number;
}

export interface ChannelInput {
    name: string;
    number: number;
    logo: string;
    group: string;
    tvg_id: string;
    stream_id: number | null;
    sort_order: number;
}
