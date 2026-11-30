// Приём файлов из Проводника через OLE. Реализован на C намеренно: Windows
// с включённой защитой потока управления не даёт вызывать Go-функции через
// таблицу виртуальных методов (процесс падает с 0xC0000409), а обычный C-код
// вызывается свободно. Go-сторона только получает уведомления.

#include <windows.h>
#include <ole2.h>
#include <shellapi.h>

// В заголовках MinGW интерфейса помощника нет — объявляем сами.
typedef struct IDropTargetHelper IDropTargetHelper;
typedef struct IDropTargetHelperVtbl {
    HRESULT(STDMETHODCALLTYPE* QueryInterface)(IDropTargetHelper*, REFIID, void**);
    ULONG(STDMETHODCALLTYPE* AddRef)(IDropTargetHelper*);
    ULONG(STDMETHODCALLTYPE* Release)(IDropTargetHelper*);
    HRESULT(STDMETHODCALLTYPE* DragEnter)(IDropTargetHelper*, HWND, IDataObject*, POINT*, DWORD*);
    HRESULT(STDMETHODCALLTYPE* DragOver)(IDropTargetHelper*, POINT*, DWORD*);
    HRESULT(STDMETHODCALLTYPE* DragLeave)(IDropTargetHelper*);
    HRESULT(STDMETHODCALLTYPE* Drop)(IDropTargetHelper*, IDataObject*, POINT*, DWORD*);
    HRESULT(STDMETHODCALLTYPE* Show)(IDropTargetHelper*, BOOL);
} IDropTargetHelperVtbl;
struct IDropTargetHelper {
    IDropTargetHelperVtbl* lpVtbl;
};

// Обратные вызовы в Go (объявлены в drop_cgo_windows.go).
void saturnDropEnter(void);
void saturnDropLeave(void);
void saturnDropFile(char* path);

typedef struct SaturnDropTarget {
    IDropTarget iface;
    LONG refs;
} SaturnDropTarget;

static SaturnDropTarget g_target;

// Идентификаторы интерфейсов заданы здесь: у MinGW нет uuid.lib с IID_*.
static const GUID kIID_IUnknown = {
    0x00000000, 0x0000, 0x0000, {0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}};
static const GUID kIID_IDropTarget = {
    0x00000122, 0x0000, 0x0000, {0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}};
static const CLSID kCLSID_DragDropHelper = {
    0x4657278A, 0x411B, 0x11D2, {0x83, 0x9A, 0x00, 0xC0, 0x4F, 0xD9, 0x18, 0xD0}};
static const IID kIID_IDropTargetHelper = {
    0x4657278B, 0x411B, 0x11D2, {0x83, 0x9A, 0x00, 0xC0, 0x4F, 0xD9, 0x18, 0xD0}};

// Помощник оболочки рисует «призрак» перетаскиваемого файла поверх нашего окна.
static IDropTargetHelper* g_helper;
static HWND g_hwnd;

static void notify_file(const WCHAR* wide)
{
    char buffer[2048];
    int size = WideCharToMultiByte(CP_UTF8, 0, wide, -1, buffer, sizeof(buffer), NULL, NULL);
    if (size > 0) {
        saturnDropFile(buffer);
    }
}

static HRESULT STDMETHODCALLTYPE Saturn_QueryInterface(IDropTarget* self, REFIID riid, void** out)
{
    if (out == NULL) {
        return E_POINTER;
    }
    if (IsEqualGUID(riid, &kIID_IUnknown) || IsEqualGUID(riid, &kIID_IDropTarget)) {
        *out = self;
        InterlockedIncrement(&g_target.refs);
        return S_OK;
    }
    *out = NULL;
    return E_NOINTERFACE;
}

static ULONG STDMETHODCALLTYPE Saturn_AddRef(IDropTarget* self)
{
    (void)self;
    return (ULONG)InterlockedIncrement(&g_target.refs);
}

static ULONG STDMETHODCALLTYPE Saturn_Release(IDropTarget* self)
{
    (void)self;
    return (ULONG)InterlockedDecrement(&g_target.refs);
}

static HRESULT STDMETHODCALLTYPE Saturn_DragEnter(IDropTarget* self, IDataObject* data,
                                                  DWORD keys, POINTL point, DWORD* effect)
{
    FORMATETC format = {CF_HDROP, NULL, DVASPECT_CONTENT, -1, TYMED_HGLOBAL};
    (void)self;
    (void)keys;

    if (data != NULL && data->lpVtbl->QueryGetData(data, &format) == S_OK) {
        if (effect != NULL) {
            *effect = DROPEFFECT_COPY;
        }
        if (g_helper != NULL) {
            POINT screen = {point.x, point.y};
            g_helper->lpVtbl->DragEnter(g_helper, g_hwnd, data, &screen, effect);
        }
        saturnDropEnter();
    } else if (effect != NULL) {
        *effect = DROPEFFECT_NONE;
    }
    return S_OK;
}

static HRESULT STDMETHODCALLTYPE Saturn_DragOver(IDropTarget* self, DWORD keys,
                                                 POINTL point, DWORD* effect)
{
    (void)self;
    (void)keys;
    if (effect != NULL) {
        *effect = DROPEFFECT_COPY;
    }
    if (g_helper != NULL) {
        POINT screen = {point.x, point.y};
        g_helper->lpVtbl->DragOver(g_helper, &screen, effect);
    }
    return S_OK;
}

static HRESULT STDMETHODCALLTYPE Saturn_DragLeave(IDropTarget* self)
{
    (void)self;
    if (g_helper != NULL) {
        g_helper->lpVtbl->DragLeave(g_helper);
    }
    saturnDropLeave();
    return S_OK;
}

static HRESULT STDMETHODCALLTYPE Saturn_Drop(IDropTarget* self, IDataObject* data,
                                             DWORD keys, POINTL point, DWORD* effect)
{
    FORMATETC format = {CF_HDROP, NULL, DVASPECT_CONTENT, -1, TYMED_HGLOBAL};
    STGMEDIUM medium;
    (void)self;
    (void)keys;

    if (effect != NULL) {
        *effect = DROPEFFECT_COPY;
    }
    if (g_helper != NULL) {
        POINT screen = {point.x, point.y};
        g_helper->lpVtbl->Drop(g_helper, data, &screen, effect);
    }
    if (data != NULL && data->lpVtbl->GetData(data, &format, &medium) == S_OK) {
        if (medium.hGlobal != NULL) {
            UINT count = DragQueryFileW((HDROP)medium.hGlobal, 0xFFFFFFFF, NULL, 0);
            WCHAR name[1024];
            UINT index;
            for (index = 0; index < count; index++) {
                if (DragQueryFileW((HDROP)medium.hGlobal, index, name, 1024) > 0) {
                    notify_file(name);
                }
            }
        }
        ReleaseStgMedium(&medium);
    }
    saturnDropLeave();
    return S_OK;
}

static IDropTargetVtbl g_vtbl = {
    Saturn_QueryInterface,
    Saturn_AddRef,
    Saturn_Release,
    Saturn_DragEnter,
    Saturn_DragOver,
    Saturn_DragLeave,
    Saturn_Drop,
};

// saturnRegisterDropTarget включает приём файлов для окна и возвращает HRESULT.
int saturnRegisterDropTarget(uintptr_t hwnd)
{
    HRESULT hr = OleInitialize(NULL);
    if (FAILED(hr) && hr != S_FALSE) {
        return (int)hr;
    }
    g_hwnd = (HWND)hwnd;
    if (g_helper == NULL) {
        CoCreateInstance(&kCLSID_DragDropHelper, NULL, CLSCTX_INPROC_SERVER,
                         &kIID_IDropTargetHelper, (void**)&g_helper);
    }
    g_target.iface.lpVtbl = &g_vtbl;
    g_target.refs = 1;
    hr = RegisterDragDrop((HWND)hwnd, (IDropTarget*)&g_target);
    return (int)hr;
}
