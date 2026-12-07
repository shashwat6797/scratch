<script setup lang="ts">
import { Head, Link, router, useForm, usePage } from '@inertiajs/vue3';
import {
    ArrowLeft,
    Check,
    Copy,
    Download,
    Hash,
    Lock,
    LogOut,
    Menu,
    Pencil,
    Plus,
    Search,
    Trash2,
    User,
    X,
} from 'lucide-vue-next';
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';

import logo from '../../../images/logo.svg';

interface Snippet {
    id: string;
    title: string;
    content: string;
    tags: string;
    encrypted: boolean;
    created_at: string;
    updated_at: string;
}

const props = defineProps<{
    snippets: Snippet[];
    filters: {
        q: string;
    };
}>();

const page = usePage();
const user = computed(
    () => (page.props.auth as { user?: { name: string; email: string; avatar?: string | null } } | undefined)?.user,
);

const userInitials = computed(() => {
    const name = user.value?.name?.trim() || user.value?.email || 'U';
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) {
        return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
    }
    return name.slice(0, 2).toUpperCase();
});

const searchInput = ref<HTMLInputElement | null>(null);
const search = ref(props.filters.q ?? '');
const selectedId = ref<string | null>(props.snippets[0]?.id ?? null);
const mobileView = ref<'list' | 'detail'>('list');
const copiedId = ref<string | null>(null);
const modalOpen = ref(false);
const editingSnippet = ref<Snippet | null>(null);
const deleteTarget = ref<Snippet | null>(null);
const exportModalOpen = ref(false);
const mobileMenuOpen = ref(false);
const exportMode = ref<'all' | 'tags'>('all');
const exportSelectedTags = ref<string[]>([]);
const exportFormat = ref<'json' | 'md'>('json');
const wrapLines = ref(true);

const editorLines = computed(() => Math.max(1, form.content.split('\n').length));

function onEditorKeydown(e: KeyboardEvent) {
    if (e.key === 'Tab') {
        e.preventDefault();
        const el = e.target as HTMLTextAreaElement;
        const start = el.selectionStart;
        const end = el.selectionEnd;
        form.content = `${form.content.slice(0, start)}  ${form.content.slice(end)}`;
        requestAnimationFrame(() => {
            el.selectionStart = el.selectionEnd = start + 2;
        });
    }
}

function formatJsonContent() {
    try {
        const parsed = JSON.parse(form.content);
        form.content = JSON.stringify(parsed, null, 2);
    } catch {
        // Not valid JSON; leave as-is
    }
}

function trimContent() {
    form.content = form.content
        .split('\n')
        .map((line) => line.trimEnd())
        .join('\n')
        .trim();
}

const form = useForm({
    title: '',
    content: '',
    tags: '',
    encrypted: false,
    password: '',
});

const encryptConfirmOpen = ref(false);
const encryptTargetState = ref(false);
const decryptPasswordInput = ref('');

function requestEncryptToggle() {
    encryptTargetState.value = !form.encrypted;
    decryptPasswordInput.value = '';
    encryptConfirmOpen.value = true;
}

function confirmEncryptToggle() {
    if (!encryptTargetState.value && !decryptPasswordInput.value) {
        return;
    }
    form.encrypted = encryptTargetState.value;
    if (!encryptTargetState.value) {
        form.password = decryptPasswordInput.value;
    } else {
        form.password = '';
    }
    encryptConfirmOpen.value = false;
    decryptPasswordInput.value = '';
}

const tagInput = ref('');
const tagChips = ref<string[]>([]);

function syncTagsToForm() {
    form.tags = tagChips.value.join(', ');
}

function addTagChip() {
    const raw = tagInput.value.replace(/,/g, '').trim();
    if (raw && !tagChips.value.includes(raw)) {
        tagChips.value = [...tagChips.value, raw];
        syncTagsToForm();
    }
    tagInput.value = '';
}

function removeTagChip(tag: string) {
    tagChips.value = tagChips.value.filter((t) => t !== tag);
    syncTagsToForm();
}

function onTagKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' || e.key === ',') {
        e.preventDefault();
        addTagChip();
    } else if (e.key === 'Backspace' && !tagInput.value && tagChips.value.length > 0) {
        tagChips.value = tagChips.value.slice(0, -1);
        syncTagsToForm();
    }
}

const selectedSnippet = computed(
    () => props.snippets.find((s) => s.id === selectedId.value) ?? props.snippets[0] ?? null,
);

watch(
    () => props.snippets,
    (list) => {
        if (!list.some((s) => s.id === selectedId.value)) {
            selectedId.value = list[0]?.id ?? null;
        }
    },
);

let searchTimer: ReturnType<typeof setTimeout> | undefined;

watch(search, (value) => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
        router.get('/', value.trim() ? { q: value.trim() } : {}, {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        });
    }, 150);
});

function openCreateModal() {
    editingSnippet.value = null;
    form.reset();
    form.clearErrors();
    tagChips.value = [];
    tagInput.value = '';
    modalOpen.value = true;
}

function openEditModal(snippet: Snippet) {
    editingSnippet.value = snippet;
    form.title = snippet.title;
    form.content = snippet.content;
    form.tags = snippet.tags;
    form.encrypted = snippet.encrypted;
    form.password = '';
    tagChips.value = parseTags(snippet.tags);
    tagInput.value = '';
    form.clearErrors();
    modalOpen.value = true;
}

function closeModal() {
    modalOpen.value = false;
    editingSnippet.value = null;
}

function submitSnippet() {
    if (editingSnippet.value) {
        form.patch(`/snippets/${editingSnippet.value.id}`, {
            preserveScroll: true,
            onSuccess: () => closeModal(),
        });
    } else {
        form.post('/snippets', {
            preserveScroll: true,
            onSuccess: () => closeModal(),
        });
    }
}

function deleteSnippet(snippet: Snippet) {
    deleteTarget.value = snippet;
}

function confirmDelete() {
    if (!deleteTarget.value) return;
    const target = deleteTarget.value;
    deleteTarget.value = null;
    router.delete(`/snippets/${target.id}`, {
        preserveScroll: true,
    });
}

const allTags = computed(() => {
    const set = new Set<string>();
    for (const s of props.snippets) {
        for (const t of parseTags(s.tags)) set.add(t);
    }
    return Array.from(set).sort((a, b) => a.localeCompare(b));
});

function toggleExportTag(tag: string) {
    if (exportSelectedTags.value.includes(tag)) {
        exportSelectedTags.value = exportSelectedTags.value.filter((t) => t !== tag);
    } else {
        exportSelectedTags.value = [...exportSelectedTags.value, tag];
    }
}

function runExport() {
    const items =
        exportMode.value === 'all' || exportSelectedTags.value.length === 0
            ? props.snippets
            : props.snippets.filter((s) => parseTags(s.tags).some((t) => exportSelectedTags.value.includes(t)));

    let content = '';
    let mime = 'application/json';
    let ext = 'json';

    if (exportFormat.value === 'json') {
        content = JSON.stringify(
            items.map(({ title, content: body, tags }) => ({ title, content: body, tags })),
            null,
            2,
        );
    } else {
        mime = 'text/markdown';
        ext = 'md';
        content = items
            .map((s) => {
                const tagLine = s.tags ? `\nTags: ${s.tags}` : '';
                return `## ${s.title}${tagLine}\n\n\`\`\`\n${s.content}\n\`\`\``;
            })
            .join('\n\n---\n\n');
    }

    const blob = new Blob([content], { type: mime });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `snippets-export.${ext}`;
    a.click();
    URL.revokeObjectURL(url);
    exportModalOpen.value = false;
}

async function copySnippet(snippet: Snippet) {
    try {
        await navigator.clipboard.writeText(snippet.content);
        copiedId.value = snippet.id;
        setTimeout(() => {
            if (copiedId.value === snippet.id) {
                copiedId.value = null;
            }
        }, 1400);
    } catch {
        // Clipboard API unavailable
    }
}

function parseTags(tags: string): string[] {
    return tags
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean);
}

function padIndex(i: number): string {
    return String(i + 1).padStart(2, '0');
}

function logout() {
    router.post('/logout');
}

function moveSelection(delta: number) {
    if (props.snippets.length === 0) return;
    const idx = props.snippets.findIndex((s) => s.id === selectedSnippet.value?.id);
    const nextIdx = Math.max(0, Math.min(props.snippets.length - 1, idx + delta));
    selectedId.value = props.snippets[nextIdx].id;
}

function onKeydown(e: KeyboardEvent) {
    const target = e.target as HTMLElement | null;
    const isTyping = target && ['INPUT', 'TEXTAREA'].includes(target.tagName);

    if (e.key === 'Escape') {
        if (modalOpen.value) {
            e.preventDefault();
            closeModal();
            return;
        }
        if (exportModalOpen.value) {
            e.preventDefault();
            exportModalOpen.value = false;
            return;
        }
        if (deleteTarget.value) {
            e.preventDefault();
            deleteTarget.value = null;
            return;
        }
    }

    if (isTyping || modalOpen.value || exportModalOpen.value || deleteTarget.value) return;

    if (e.key === '/') {
        e.preventDefault();
        searchInput.value?.focus();
    } else if (e.key === 'n') {
        e.preventDefault();
        openCreateModal();
    } else if (e.shiftKey && (e.key === 'E' || e.key === 'e')) {
        e.preventDefault();
        exportModalOpen.value = true;
    } else if (e.key === 'ArrowDown' || e.key === 'j') {
        e.preventDefault();
        moveSelection(1);
    } else if (e.key === 'ArrowUp' || e.key === 'k') {
        e.preventDefault();
        moveSelection(-1);
    } else if ((e.key === 'Enter' || e.key === 'y') && selectedSnippet.value) {
        e.preventDefault();
        void copySnippet(selectedSnippet.value);
    }
}

onMounted(() => window.addEventListener('keydown', onKeydown));
onUnmounted(() => window.removeEventListener('keydown', onKeydown));
</script>

<template>
    <Head title="Scratch" />

    <div class="flex h-dvh flex-col overflow-hidden bg-[#1a1b26] text-[#c0caf5]">
        <!-- Top Bar -->
        <header
            class="relative flex shrink-0 items-center gap-2 border-b border-[#414868] bg-[#16161e] px-3 py-3 shadow-sm sm:gap-3.5 sm:px-6 sm:py-4"
        >
            <img :src="logo" alt="Scratch" title="Scratch" class="hidden h-11 w-11 shrink-0 md:block" />

            <!-- Search Input -->
            <div class="relative flex-1">
                <Search
                    class="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[#7aa2f7]"
                />
                <input
                    ref="searchInput"
                    v-model="search"
                    type="text"
                    placeholder="Search snippets, tags, or commands...  [/]"
                    class="w-full rounded-md border border-[#414868] bg-[#1a1b26] py-2 pl-9 pr-16 font-mono text-xs text-[#c0caf5] placeholder-[#565f89] shadow-sm transition-colors focus:border-[#7aa2f7] focus:outline-none"
                />
                <button
                    v-if="search"
                    type="button"
                    class="absolute right-1.5 top-1/2 inline-flex -translate-y-1/2 items-center justify-center gap-1 rounded border border-[#414868] border-b-2 bg-[#16161e] px-1.5 py-0.5 font-mono text-[10px] leading-none uppercase text-[#9aa5ce] hover:border-[#f7768e] hover:text-[#f7768e] active:translate-y-[calc(-50%+1px)] active:border-b"
                    @click="search = ''"
                >
                    <X class="h-3 w-3" />
                    <span>Clear</span>
                </button>
            </div>

            <!-- Mobile Hamburger Button -->
            <button
                type="button"
                aria-label="Menu"
                class="inline-flex shrink-0 items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] p-2 text-[#c0caf5] shadow-sm transition-colors hover:border-[#7aa2f7] hover:text-[#7aa2f7] active:translate-y-px active:border-b md:hidden"
                @click="mobileMenuOpen = !mobileMenuOpen"
            >
                <X v-if="mobileMenuOpen" class="h-4 w-4" />
                <Menu v-else class="h-4 w-4" />
            </button>

            <!-- Tactile Keycap New Button -->
            <button
                type="button"
                class="hidden shrink-0 items-center justify-center gap-2 rounded-md border border-[#7aa2f7] border-b-2 border-b-[#565f89] bg-[#7aa2f7] px-3.5 py-2 font-mono text-xs font-bold leading-none uppercase tracking-wider text-[#1a1b26] shadow-sm transition-all hover:border-[#7dcfff] hover:bg-[#7dcfff] active:translate-y-px active:border-b md:inline-flex"
                @click="openCreateModal"
            >
                <Plus class="h-3.5 w-3.5 shrink-0 stroke-[2.5]" />
                <span class="leading-none">New</span>
            </button>

            <button
                type="button"
                class="hidden shrink-0 items-center justify-center gap-1.5 rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-3 py-2 font-mono text-xs leading-none text-[#a9b1d6] shadow-sm transition-colors hover:border-[#7dcfff] hover:text-[#7dcfff] active:translate-y-px active:border-b md:inline-flex"
                @click="exportModalOpen = true"
            >
                <Download class="h-3.5 w-3.5" />
                <span>Export</span>
            </button>

            <div class="hidden shrink-0 items-center gap-2.5 border-l border-[#414868] pl-3 md:flex">
                <Link
                    v-if="user"
                    href="/profile"
                    title="Profile Settings"
                    class="inline-flex h-8 w-8 items-center justify-center overflow-hidden rounded-md border border-[#7aa2f7]/60 border-b-2 bg-[#1a1b26] font-mono text-xs font-bold leading-none text-[#7aa2f7] shadow-sm transition-all hover:border-[#7dcfff] hover:text-[#7dcfff] active:translate-y-px active:border-b"
                >
                    <img v-if="user.avatar" :src="user.avatar" :alt="user.name" class="h-full w-full object-cover" />
                    <span v-else>{{ userInitials }}</span>
                </Link>
                <button
                    type="button"
                    title="Logout"
                    class="inline-flex items-center justify-center gap-1.5 rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-2 py-2 font-mono text-xs leading-none text-[#a9b1d6] shadow-sm transition-colors hover:border-[#f7768e] hover:text-[#f7768e] active:translate-y-px active:border-b sm:px-2.5 sm:py-1.5"
                    @click="logout"
                >
                    <LogOut class="h-3.5 w-3.5" />
                    <span class="hidden md:inline">Logout</span>
                </button>
            </div>

            <!-- Mobile Dropdown Menu -->
            <div
                v-if="mobileMenuOpen"
                class="absolute inset-x-0 top-full z-40 border-b border-[#414868] bg-[#16161e] p-3 shadow-xl md:hidden"
            >
                <div class="flex flex-col gap-2">
                    <button
                        type="button"
                        class="flex w-full items-center gap-2.5 rounded-md border border-[#7aa2f7] border-b-2 border-b-[#565f89] bg-[#7aa2f7] px-3 py-2.5 font-mono text-xs font-bold uppercase tracking-wider text-[#1a1b26] active:translate-y-px active:border-b"
                        @click="
                            mobileMenuOpen = false;
                            openCreateModal();
                        "
                    >
                        <Plus class="h-4 w-4 stroke-[2.5]" />
                        <span>New Snippet</span>
                    </button>
                    <Link
                        href="/profile"
                        class="flex w-full items-center gap-2.5 rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-3 py-2.5 font-mono text-xs uppercase tracking-wider text-[#c0caf5] active:translate-y-px active:border-b"
                        @click="mobileMenuOpen = false"
                    >
                        <User class="h-4 w-4 text-[#7aa2f7]" />
                        <span>Profile</span>
                    </Link>
                    <button
                        type="button"
                        class="flex w-full items-center gap-2.5 rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-3 py-2.5 font-mono text-xs uppercase tracking-wider text-[#f7768e] active:translate-y-px active:border-b"
                        @click="
                            mobileMenuOpen = false;
                            logout();
                        "
                    >
                        <LogOut class="h-4 w-4" />
                        <span>Logout</span>
                    </button>
                </div>
            </div>
        </header>

        <!-- Master-Detail Split -->
        <div class="flex min-h-0 flex-1 flex-col md:flex-row">
            <!-- Left Master Index -->
            <aside
                class="w-full shrink-0 overflow-y-auto bg-[#16161e] md:w-80 md:border-r md:border-[#414868] lg:w-96"
                :class="mobileView === 'list' ? 'flex-1 md:flex-none' : 'hidden md:block'"
            >
                <div
                    class="flex items-center justify-between border-b border-[#414868] bg-[#1a1b26]/40 px-3.5 py-2 font-mono text-[10px] uppercase tracking-widest text-[#565f89]"
                >
                    <span>INDEX // {{ String(snippets.length).padStart(2, '0') }}</span>
                    <span class="hidden sm:inline">J/K NAV · Y COPY</span>
                </div>

                <div v-if="snippets.length === 0" class="p-6 text-center font-mono text-xs text-[#565f89]">
                    {{ search ? `NO MATCH: "${search}"` : 'EMPTY INDEX' }}
                </div>

                <div class="space-y-1 p-2">
                    <button
                        v-for="(snippet, idx) in snippets"
                        :key="snippet.id"
                        type="button"
                        class="flex w-full items-start gap-2.5 rounded-md border px-3 py-2.5 text-left transition-all"
                        :class="
                            selectedSnippet?.id === snippet.id
                                ? 'border-[#7aa2f7]/60 bg-[#1a1b26] text-[#c0caf5] shadow-sm'
                                : 'border-transparent text-[#a9b1d6] hover:border-[#414868]/60 hover:bg-[#1a1b26]/50'
                        "
                        @click="
                            selectedId = snippet.id;
                            mobileView = 'detail';
                        "
                    >
                        <div class="mt-0.5 flex shrink-0 items-center gap-1.5">
                            <span
                                class="inline-block h-2 w-2 rounded-xs transition-colors"
                                :class="selectedSnippet?.id === snippet.id ? 'bg-[#7aa2f7]' : 'bg-[#414868]'"
                            />
                            <span class="font-mono text-[10px] leading-none text-[#565f89]">{{ padIndex(idx) }}</span>
                        </div>

                        <div class="min-w-0 flex-1">
                            <div class="truncate font-mono text-xs font-semibold leading-snug">
                                {{ snippet.title }}
                            </div>
                            <div v-if="parseTags(snippet.tags).length" class="mt-1.5 flex flex-wrap gap-1">
                                <span
                                    v-for="tag in parseTags(snippet.tags)"
                                    :key="tag"
                                    class="inline-flex items-center gap-0.5 rounded border border-[#414868] bg-[#16161e] px-1.5 py-0.5 font-mono text-[10px] leading-none text-[#7dcfff]"
                                >
                                    <Hash class="h-2.5 w-2.5 opacity-70" />
                                    <span>{{ tag }}</span>
                                </span>
                            </div>
                        </div>
                    </button>
                </div>
            </aside>

            <!-- Right Detail Buffer -->
            <main
                class="min-h-0 min-w-0 flex-1 flex-col bg-[#1a1b26]"
                :class="mobileView === 'detail' ? 'flex' : 'hidden md:flex'"
            >
                <div v-if="!selectedSnippet" class="flex flex-1 flex-col items-center justify-center p-8 text-center">
                    <p class="font-mono text-xs uppercase tracking-widest text-[#a9b1d6]">
                        {{ search ? `NO MATCHING RECORDS FOR "${search}"` : 'BUFFER EMPTY' }}
                    </p>
                    <p class="mt-1.5 font-mono text-xs text-[#565f89]">
                        {{
                            search ? 'Adjust query or clear filter.' : 'Press [N] to store a command, payload, or URL.'
                        }}
                    </p>
                    <button
                        v-if="!search"
                        type="button"
                        class="mt-5 inline-flex items-center justify-center gap-1.5 rounded-md border border-[#7aa2f7] border-b-2 bg-[#16161e] px-4 py-2 font-mono text-xs leading-none uppercase tracking-widest text-[#7aa2f7] shadow-sm transition-colors hover:bg-[#7aa2f7] hover:text-[#1a1b26] active:translate-y-px active:border-b"
                        @click="openCreateModal"
                    >
                        <Plus class="h-3.5 w-3.5" />
                        <span>New Snippet</span>
                    </button>
                </div>

                <template v-else>
                    <!-- Detail Header -->
                    <div
                        class="flex flex-col items-stretch gap-3 border-b border-[#414868] bg-[#16161e]/60 px-4 py-3 sm:flex-row sm:items-center sm:justify-between sm:px-6 sm:py-4"
                    >
                        <div class="flex min-w-0 flex-1 items-start gap-2.5">
                            <button
                                type="button"
                                title="Back to list"
                                class="mt-0.5 inline-flex shrink-0 items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] p-1.5 text-[#a9b1d6] shadow-sm transition-colors hover:border-[#7aa2f7] hover:text-[#7aa2f7] active:translate-y-px active:border-b md:hidden"
                                @click="mobileView = 'list'"
                            >
                                <ArrowLeft class="h-3.5 w-3.5" />
                            </button>
                            <div class="min-w-0 flex-1">
                                <h1 class="truncate font-mono text-base font-semibold text-[#c0caf5]">
                                    {{ selectedSnippet.title }}
                                </h1>
                                <div v-if="parseTags(selectedSnippet.tags).length" class="mt-2 flex flex-wrap gap-1.5">
                                    <button
                                        v-for="tag in parseTags(selectedSnippet.tags)"
                                        :key="tag"
                                        type="button"
                                        class="inline-flex items-center justify-center gap-1 rounded border border-[#414868] border-b-2 bg-[#16161e] px-2 py-1 font-mono text-[10px] leading-none uppercase tracking-wider text-[#7dcfff] shadow-sm transition-colors hover:border-[#7dcfff] active:translate-y-px active:border-b"
                                        @click="search = tag"
                                    >
                                        <Hash class="h-2.5 w-2.5" />
                                        <span>{{ tag }}</span>
                                    </button>
                                </div>
                            </div>
                        </div>

                        <!-- Tactile Action Keys -->
                        <div class="flex shrink-0 items-center gap-2">
                            <button
                                type="button"
                                class="inline-flex items-center justify-center gap-1.5 rounded-md border border-b-2 px-3 py-1.5 font-mono text-xs font-semibold leading-none uppercase tracking-wider shadow-sm transition-all active:translate-y-px active:border-b"
                                :class="
                                    copiedId === selectedSnippet.id
                                        ? 'border-[#9ece6a] bg-[#9ece6a] text-[#1a1b26]'
                                        : 'border-[#73daca] bg-[#16161e] text-[#73daca] hover:bg-[#73daca] hover:text-[#1a1b26]'
                                "
                                @click="copySnippet(selectedSnippet)"
                            >
                                <Check v-if="copiedId === selectedSnippet.id" class="h-3.5 w-3.5" />
                                <Copy v-else class="h-3.5 w-3.5" />
                                <span>{{ copiedId === selectedSnippet.id ? 'Copied' : 'Copy' }}</span>
                            </button>
                            <button
                                type="button"
                                class="inline-flex items-center justify-center gap-1.5 rounded-md border border-[#414868] border-b-2 bg-[#16161e] px-3 py-1.5 font-mono text-xs leading-none uppercase tracking-wider text-[#a9b1d6] shadow-sm transition-colors hover:border-[#e0af68] hover:text-[#e0af68] active:translate-y-px active:border-b"
                                @click="openEditModal(selectedSnippet)"
                            >
                                <Pencil class="h-3.5 w-3.5" />
                                <span>Edit</span>
                            </button>
                            <button
                                type="button"
                                class="inline-flex items-center justify-center gap-1.5 rounded-md border border-[#414868] border-b-2 bg-[#16161e] px-3 py-1.5 font-mono text-xs leading-none uppercase tracking-wider text-[#a9b1d6] shadow-sm transition-colors hover:border-[#f7768e] hover:text-[#f7768e] active:translate-y-px active:border-b"
                                @click="deleteSnippet(selectedSnippet)"
                            >
                                <Trash2 class="h-3.5 w-3.5" />
                                <span>Del</span>
                            </button>
                        </div>
                    </div>

                    <!-- Payload Output -->
                    <div class="min-h-0 flex-1 overflow-auto p-4 sm:p-6">
                        <div class="mb-2 font-mono text-[10px] uppercase tracking-widest text-[#565f89]">PAYLOAD</div>
                        <pre
                            class="overflow-x-auto rounded-md border border-[#414868] bg-[#16161e] p-3.5 font-mono text-xs leading-relaxed text-[#c0caf5] shadow-md sm:p-5"
                        ><code>{{ selectedSnippet.content }}</code></pre>
                    </div>
                </template>
            </main>
        </div>

        <!-- Encrypt / Decrypt Confirmation Modal -->
        <div
            v-if="encryptConfirmOpen"
            class="fixed inset-0 z-[60] flex items-center justify-center bg-black/75 p-4"
            @click.self="encryptConfirmOpen = false"
        >
            <div class="w-full max-w-md rounded-md border border-[#bb9af7] bg-[#16161e] p-5 shadow-2xl">
                <div class="mb-3 flex items-center gap-2 border-b border-[#414868] pb-2.5">
                    <Lock class="h-4 w-4 text-[#bb9af7]" />
                    <h3 class="font-mono text-xs font-semibold uppercase tracking-widest text-[#c0caf5]">
                        {{ encryptTargetState ? 'Enable Encryption' : 'Disable Encryption' }}
                    </h3>
                </div>
                <p class="font-mono text-xs leading-relaxed text-[#a9b1d6]">
                    {{
                        encryptTargetState
                            ? 'This snippet payload will be encrypted at rest and indexed with blind tokens for search.'
                            : 'Enter your account password to disable encryption and store this snippet in plaintext.'
                    }}
                </p>
                <div v-if="!encryptTargetState" class="mt-4">
                    <label
                        for="decrypt-password"
                        class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#bb9af7]"
                    >
                        Account Password
                    </label>
                    <input
                        id="decrypt-password"
                        v-model="decryptPasswordInput"
                        type="password"
                        autocomplete="current-password"
                        placeholder="••••••••"
                        class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] focus:border-[#bb9af7] focus:outline-none"
                        @keydown.enter.prevent="confirmEncryptToggle"
                    />
                </div>
                <div class="mt-5 flex items-center justify-end gap-3">
                    <button
                        type="button"
                        class="rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-3.5 py-1.5 font-mono text-xs uppercase tracking-wider text-[#a9b1d6] hover:border-[#9aa5ce]"
                        @click="encryptConfirmOpen = false"
                    >
                        Cancel
                    </button>
                    <button
                        type="button"
                        :disabled="!encryptTargetState && !decryptPasswordInput"
                        class="rounded-md border border-[#bb9af7] border-b-2 bg-[#bb9af7] px-3.5 py-1.5 font-mono text-xs font-bold uppercase tracking-wider text-[#1a1b26] hover:opacity-90 disabled:opacity-50"
                        @click="confirmEncryptToggle"
                    >
                        Confirm
                    </button>
                </div>
            </div>
        </div>

        <!-- Create / Edit Modal -->
        <Transition
            enter-active-class="transition duration-150 ease-out"
            enter-from-class="opacity-0"
            enter-to-class="opacity-100"
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100"
            leave-to-class="opacity-0"
        >
            <div
                v-if="modalOpen"
                class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
                @click.self="closeModal"
            >
                <div
                    class="max-h-[90dvh] w-full max-w-3xl overflow-y-auto rounded-md border border-[#7aa2f7] bg-[#16161e] p-4 shadow-2xl sm:p-6"
                >
                    <div class="mb-4 flex items-center justify-between border-b border-[#414868] pb-3">
                        <div class="flex items-center gap-2">
                            <span class="inline-block h-2 w-2 rounded-xs bg-[#ff9e64]" />
                            <h2
                                class="font-mono text-xs font-semibold uppercase tracking-widest leading-none text-[#c0caf5]"
                            >
                                {{ editingSnippet ? 'Edit Snippet' : 'New Snippet' }}
                            </h2>
                        </div>
                        <button
                            type="button"
                            class="inline-flex items-center justify-center gap-1 rounded border border-[#414868] border-b-2 bg-[#1a1b26] px-2 py-1 font-mono text-[10px] leading-none text-[#9aa5ce] hover:border-[#f7768e] hover:text-[#f7768e] active:translate-y-px active:border-b"
                            @click="closeModal"
                        >
                            <X class="h-3 w-3" />
                            <span>ESC</span>
                        </button>
                    </div>

                    <form class="space-y-4" @submit.prevent="submitSnippet">
                        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                            <div>
                                <label
                                    for="snippet-title"
                                    class="mb-1.5 flex items-center gap-1.5 font-mono text-[10px] font-semibold uppercase tracking-widest text-[#7aa2f7]"
                                >
                                    <span class="inline-block h-1.5 w-1.5 rounded-xs bg-[#7aa2f7]" />
                                    <span>Title</span>
                                </label>
                                <input
                                    id="snippet-title"
                                    v-model="form.title"
                                    type="text"
                                    required
                                    autofocus
                                    placeholder="e.g. Nginx reload & config test"
                                    class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] shadow-sm transition-colors focus:border-[#7aa2f7] focus:outline-none"
                                />
                                <p v-if="form.errors.title" class="mt-1 font-mono text-xs text-[#f7768e]">
                                    {{ form.errors.title }}
                                </p>
                            </div>

                            <div>
                                <label
                                    for="snippet-tags"
                                    class="mb-1.5 flex items-center gap-1.5 font-mono text-[10px] font-semibold uppercase tracking-widest text-[#7dcfff]"
                                >
                                    <span class="inline-block h-1.5 w-1.5 rounded-xs bg-[#7dcfff]" />
                                    <span>Tags (press Enter)</span>
                                </label>
                                <div
                                    class="flex min-h-[38px] flex-wrap items-center gap-1.5 rounded-md border border-[#414868] bg-[#1a1b26] px-2.5 py-1.5 shadow-sm transition-colors focus-within:border-[#7dcfff]"
                                >
                                    <span
                                        v-for="tag in tagChips"
                                        :key="tag"
                                        class="inline-flex items-center gap-1 rounded border border-[#7dcfff]/40 bg-[#16161e] px-1.5 py-0.5 font-mono text-[11px] leading-none text-[#7dcfff]"
                                    >
                                        <Hash class="h-2.5 w-2.5 opacity-70" />
                                        <span>{{ tag }}</span>
                                        <button
                                            type="button"
                                            class="ml-0.5 text-[#565f89] hover:text-[#f7768e]"
                                            @click="removeTagChip(tag)"
                                        >
                                            <X class="h-2.5 w-2.5" />
                                        </button>
                                    </span>
                                    <input
                                        id="snippet-tags"
                                        v-model="tagInput"
                                        type="text"
                                        placeholder="Add tag..."
                                        class="min-w-[80px] flex-1 bg-transparent font-mono text-xs text-[#c0caf5] placeholder-[#565f89] focus:outline-none"
                                        @keydown="onTagKeydown"
                                        @blur="addTagChip"
                                    />
                                </div>
                                <p v-if="form.errors.tags" class="mt-1 font-mono text-xs text-[#f7768e]">
                                    {{ form.errors.tags }}
                                </p>
                            </div>
                        </div>

                        <div>
                            <div class="mb-1.5 flex items-center justify-between">
                                <label
                                    for="snippet-content"
                                    class="flex items-center gap-1.5 font-mono text-[10px] font-semibold uppercase tracking-widest text-[#bb9af7]"
                                >
                                    <span class="inline-block h-1.5 w-1.5 rounded-xs bg-[#bb9af7]" />
                                    <span>Payload / Command / URL</span>
                                </label>
                                <span class="font-mono text-[10px] text-[#565f89]">
                                    LN {{ editorLines }} · {{ form.content.length }} CHARS
                                </span>
                            </div>

                            <!-- Code Editor Container -->
                            <div
                                class="overflow-hidden rounded-md border border-[#414868] bg-[#1a1b26] shadow-sm focus-within:border-[#bb9af7]"
                            >
                                <!-- Editor Toolbar -->
                                <div
                                    class="flex items-center justify-between border-b border-[#414868]/70 bg-[#24283b]/60 px-2.5 py-1.5"
                                >
                                    <div class="flex items-center gap-1.5">
                                        <button
                                            type="button"
                                            class="rounded border border-[#414868] bg-[#1a1b26] px-2 py-0.5 font-mono text-[10px] text-[#9ece6a] transition-colors hover:border-[#9ece6a]"
                                            @click="formatJsonContent"
                                        >
                                            Format JSON
                                        </button>
                                        <button
                                            type="button"
                                            class="rounded border border-[#414868] bg-[#1a1b26] px-2 py-0.5 font-mono text-[10px] text-[#e0af68] transition-colors hover:border-[#e0af68]"
                                            @click="trimContent"
                                        >
                                            Trim
                                        </button>
                                    </div>
                                    <button
                                        type="button"
                                        class="rounded border px-2 py-0.5 font-mono text-[10px] transition-colors"
                                        :class="
                                            wrapLines
                                                ? 'border-[#7aa2f7]/60 bg-[#1a1b26] text-[#7aa2f7]'
                                                : 'border-[#414868] bg-[#1a1b26] text-[#565f89]'
                                        "
                                        @click="wrapLines = !wrapLines"
                                    >
                                        Wrap: {{ wrapLines ? 'ON' : 'OFF' }}
                                    </button>
                                </div>

                                <!-- Gutter + Textarea -->
                                <div class="flex">
                                    <div
                                        aria-hidden="true"
                                        class="select-none border-r border-[#414868]/50 bg-[#16161e] px-2.5 py-2.5 text-right font-mono text-xs leading-relaxed text-[#565f89]"
                                    >
                                        <div v-for="n in editorLines" :key="n">{{ n }}</div>
                                    </div>
                                    <textarea
                                        id="snippet-content"
                                        v-model="form.content"
                                        rows="12"
                                        required
                                        spellcheck="false"
                                        placeholder="sudo nginx -t && sudo systemctl reload nginx"
                                        class="w-full flex-1 resize-y bg-transparent px-3 py-2.5 font-mono text-xs leading-relaxed text-[#c0caf5] placeholder-[#565f89] focus:outline-none"
                                        :class="wrapLines ? 'whitespace-pre-wrap' : 'whitespace-pre overflow-x-auto'"
                                        @keydown="onEditorKeydown"
                                    />
                                </div>
                            </div>
                            <p v-if="form.errors.content" class="mt-1 font-mono text-xs text-[#f7768e]">
                                {{ form.errors.content }}
                            </p>
                        </div>

                        <div class="flex flex-wrap items-center justify-between gap-3 border-t border-[#414868] pt-4">
                            <button
                                type="button"
                                class="inline-flex items-center gap-2 rounded-md border px-3 py-1.5 font-mono text-xs transition-colors"
                                :class="
                                    form.encrypted
                                        ? 'border-[#bb9af7] bg-[#bb9af7]/15 text-[#bb9af7]'
                                        : 'border-[#414868] bg-[#1a1b26] text-[#a9b1d6] hover:border-[#7aa2f7]'
                                "
                                @click="requestEncryptToggle"
                            >
                                <Lock class="h-3.5 w-3.5" />
                                <span>Encrypt: {{ form.encrypted ? 'ON' : 'OFF' }}</span>
                            </button>

                            <div class="flex items-center gap-3">
                                <button
                                    type="button"
                                    class="inline-flex items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-4 py-2 font-mono text-xs leading-none uppercase tracking-wider text-[#a9b1d6] shadow-sm hover:border-[#9aa5ce] active:translate-y-px active:border-b"
                                    @click="closeModal"
                                >
                                    Cancel
                                </button>
                                <button
                                    type="submit"
                                    :disabled="form.processing"
                                    class="inline-flex items-center justify-center rounded-md border border-[#7aa2f7] border-b-2 border-b-[#565f89] bg-[#7aa2f7] px-4 py-2 font-mono text-xs font-bold leading-none uppercase tracking-widest text-[#1a1b26] shadow-sm transition-all hover:border-[#7dcfff] hover:bg-[#7dcfff] active:translate-y-px active:border-b disabled:opacity-50"
                                >
                                    {{ form.processing ? 'Saving...' : editingSnippet ? 'Update' : 'Save' }}
                                </button>
                            </div>
                        </div>
                    </form>
                </div>
            </div>
        </Transition>

        <!-- Delete Confirmation Modal -->
        <Transition
            enter-active-class="transition duration-150 ease-out"
            enter-from-class="opacity-0"
            enter-to-class="opacity-100"
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100"
            leave-to-class="opacity-0"
        >
            <div
                v-if="deleteTarget"
                class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
                @click.self="deleteTarget = null"
            >
                <div class="w-full max-w-md rounded-md border border-[#f7768e] bg-[#16161e] p-6 shadow-2xl">
                    <div class="mb-3 flex items-center gap-2 border-b border-[#414868] pb-3">
                        <span class="inline-block h-2 w-2 rounded-xs bg-[#f7768e]" />
                        <h2
                            class="font-mono text-xs font-semibold uppercase tracking-widest leading-none text-[#c0caf5]"
                        >
                            Confirm Delete
                        </h2>
                    </div>
                    <p class="font-mono text-xs leading-relaxed text-[#a9b1d6]">
                        Delete <span class="font-semibold text-[#c0caf5]">"{{ deleteTarget.title }}"</span>? This action
                        cannot be undone.
                    </p>
                    <div class="mt-5 flex items-center justify-end gap-3">
                        <button
                            type="button"
                            class="inline-flex items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-4 py-2 font-mono text-xs leading-none uppercase tracking-wider text-[#a9b1d6] shadow-sm hover:border-[#9aa5ce] active:translate-y-px active:border-b"
                            @click="deleteTarget = null"
                        >
                            Cancel
                        </button>
                        <button
                            type="button"
                            class="inline-flex items-center justify-center gap-1.5 rounded-md border border-[#f7768e] border-b-2 border-b-[#565f89] bg-[#f7768e] px-4 py-2 font-mono text-xs font-bold leading-none uppercase tracking-widest text-[#1a1b26] shadow-sm transition-all hover:opacity-90 active:translate-y-px active:border-b"
                            @click="confirmDelete"
                        >
                            <Trash2 class="h-3.5 w-3.5" />
                            <span>Delete</span>
                        </button>
                    </div>
                </div>
            </div>
        </Transition>

        <!-- Export Modal -->
        <Transition
            enter-active-class="transition duration-150 ease-out"
            enter-from-class="opacity-0"
            enter-to-class="opacity-100"
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100"
            leave-to-class="opacity-0"
        >
            <div
                v-if="exportModalOpen"
                class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
                @click.self="exportModalOpen = false"
            >
                <div class="w-full max-w-lg rounded-md border border-[#7dcfff] bg-[#16161e] p-6 shadow-2xl">
                    <div class="mb-4 flex items-center justify-between border-b border-[#414868] pb-3">
                        <div class="flex items-center gap-2">
                            <span class="inline-block h-2 w-2 rounded-xs bg-[#7dcfff]" />
                            <h2
                                class="font-mono text-xs font-semibold uppercase tracking-widest leading-none text-[#c0caf5]"
                            >
                                Export Snippets
                            </h2>
                        </div>
                        <button
                            type="button"
                            class="inline-flex items-center justify-center gap-1 rounded border border-[#414868] border-b-2 bg-[#1a1b26] px-2 py-1 font-mono text-[10px] leading-none text-[#9aa5ce] hover:border-[#f7768e] hover:text-[#f7768e] active:translate-y-px active:border-b"
                            @click="exportModalOpen = false"
                        >
                            <X class="h-3 w-3" />
                            <span>ESC</span>
                        </button>
                    </div>

                    <div class="space-y-4">
                        <div>
                            <div class="mb-2 font-mono text-[10px] uppercase tracking-widest text-[#a9b1d6]">Scope</div>
                            <div class="flex gap-2">
                                <button
                                    type="button"
                                    class="flex-1 rounded-md border border-b-2 px-3 py-2 font-mono text-xs uppercase tracking-wider transition-all active:translate-y-px active:border-b"
                                    :class="
                                        exportMode === 'all'
                                            ? 'border-[#7aa2f7] bg-[#7aa2f7] font-bold text-[#1a1b26]'
                                            : 'border-[#414868] bg-[#1a1b26] text-[#a9b1d6]'
                                    "
                                    @click="exportMode = 'all'"
                                >
                                    All ({{ snippets.length }})
                                </button>
                                <button
                                    type="button"
                                    class="flex-1 rounded-md border border-b-2 px-3 py-2 font-mono text-xs uppercase tracking-wider transition-all active:translate-y-px active:border-b"
                                    :class="
                                        exportMode === 'tags'
                                            ? 'border-[#7aa2f7] bg-[#7aa2f7] font-bold text-[#1a1b26]'
                                            : 'border-[#414868] bg-[#1a1b26] text-[#a9b1d6]'
                                    "
                                    @click="exportMode = 'tags'"
                                >
                                    By Tags
                                </button>
                            </div>
                        </div>

                        <div v-if="exportMode === 'tags'">
                            <div class="mb-2 font-mono text-[10px] uppercase tracking-widest text-[#a9b1d6]">
                                Select Tags
                            </div>
                            <div v-if="allTags.length === 0" class="font-mono text-xs text-[#565f89]">
                                No tags available.
                            </div>
                            <div v-else class="flex flex-wrap gap-1.5">
                                <button
                                    v-for="tag in allTags"
                                    :key="tag"
                                    type="button"
                                    class="inline-flex items-center gap-1 rounded border border-b-2 px-2 py-1 font-mono text-[11px] leading-none transition-all active:translate-y-px active:border-b"
                                    :class="
                                        exportSelectedTags.includes(tag)
                                            ? 'border-[#7dcfff] bg-[#7dcfff] font-bold text-[#1a1b26]'
                                            : 'border-[#414868] bg-[#1a1b26] text-[#7dcfff]'
                                    "
                                    @click="toggleExportTag(tag)"
                                >
                                    <Hash class="h-2.5 w-2.5" />
                                    <span>{{ tag }}</span>
                                </button>
                            </div>
                        </div>

                        <div>
                            <div class="mb-2 font-mono text-[10px] uppercase tracking-widest text-[#a9b1d6]">
                                Format
                            </div>
                            <div class="flex gap-2">
                                <button
                                    type="button"
                                    class="flex-1 rounded-md border border-b-2 px-3 py-2 font-mono text-xs uppercase tracking-wider transition-all active:translate-y-px active:border-b"
                                    :class="
                                        exportFormat === 'json'
                                            ? 'border-[#9ece6a] bg-[#9ece6a] font-bold text-[#1a1b26]'
                                            : 'border-[#414868] bg-[#1a1b26] text-[#a9b1d6]'
                                    "
                                    @click="exportFormat = 'json'"
                                >
                                    JSON (.json)
                                </button>
                                <button
                                    type="button"
                                    class="flex-1 rounded-md border border-b-2 px-3 py-2 font-mono text-xs uppercase tracking-wider transition-all active:translate-y-px active:border-b"
                                    :class="
                                        exportFormat === 'md'
                                            ? 'border-[#9ece6a] bg-[#9ece6a] font-bold text-[#1a1b26]'
                                            : 'border-[#414868] bg-[#1a1b26] text-[#a9b1d6]'
                                    "
                                    @click="exportFormat = 'md'"
                                >
                                    Markdown (.md)
                                </button>
                            </div>
                        </div>
                    </div>

                    <div class="mt-6 flex items-center justify-end gap-3 border-t border-[#414868] pt-4">
                        <button
                            type="button"
                            class="inline-flex items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-4 py-2 font-mono text-xs leading-none uppercase tracking-wider text-[#a9b1d6] shadow-sm hover:border-[#9aa5ce] active:translate-y-px active:border-b"
                            @click="exportModalOpen = false"
                        >
                            Cancel
                        </button>
                        <button
                            type="button"
                            class="inline-flex items-center justify-center gap-1.5 rounded-md border border-[#7dcfff] border-b-2 border-b-[#565f89] bg-[#7dcfff] px-4 py-2 font-mono text-xs font-bold leading-none uppercase tracking-widest text-[#1a1b26] shadow-sm transition-all hover:opacity-90 active:translate-y-px active:border-b"
                            @click="runExport"
                        >
                            <Download class="h-3.5 w-3.5" />
                            <span>Download</span>
                        </button>
                    </div>
                </div>
            </div>
        </Transition>
    </div>
</template>
