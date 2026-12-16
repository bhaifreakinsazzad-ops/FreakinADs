package com.example.ui.viewmodel

import android.app.Application
import android.graphics.Bitmap
import android.util.Log
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.example.data.ai.FirebaseAiRepository
import com.example.data.local.AppDatabase
import com.example.data.local.ConnectionSettings
import com.example.data.local.DemoDataSeeder
import com.example.data.local.PreferencesManager
import com.example.data.local.VaultEntity
import com.example.data.model.AdAccount
import com.example.data.model.AdCopyPack
import com.example.data.model.AdDecisionResult
import com.example.data.model.AdGroup
import com.example.data.model.AiUiState
import com.example.data.model.AnalyticsSummary
import com.example.data.model.AttributionSnapshot
import com.example.data.model.BrandConfig
import com.example.data.model.BrandSuggestion
import com.example.data.model.Campaign
import com.example.data.model.CampaignTimePoint
import com.example.data.model.ChatMessage
import com.example.data.model.DashboardAuditResult
import com.example.data.model.LandingPageDoc
import com.example.data.model.MediaPlanResult
import com.example.data.model.OcrReceiptResult
import com.example.data.model.OpsCopilotResult
import com.example.data.model.Order
import com.example.data.model.OrderStats
import com.example.data.model.PlatformInfo
import com.example.data.model.ServiceDef
import com.example.data.model.SubAccount
import com.example.data.model.TargetAudience
import com.example.data.repository.FreakinAdsRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch

private const val TAG = "MainViewModel"

class MainViewModel(application: Application) : AndroidViewModel(application) {
    private val db = AppDatabase.getInstance(application)
    private val prefs = PreferencesManager(application)
    private val repo = FreakinAdsRepository(db, prefs)
    private val aiRepo = FirebaseAiRepository()

    val brand: StateFlow<BrandConfig> = repo.brandFlow.stateIn(
        viewModelScope, SharingStarted.WhileSubscribed(5000), BrandConfig()
    )

    val connectionSettings: StateFlow<ConnectionSettings> = repo.connectionSettingsFlow.stateIn(
        viewModelScope, SharingStarted.WhileSubscribed(5000), ConnectionSettings()
    )

    private val _selectedLocationId = MutableStateFlow("")
    val selectedLocationId: StateFlow<String> = _selectedLocationId.asStateFlow()

    private val _locations = MutableStateFlow(DemoDataSeeder.demoLocations())
    val locations: StateFlow<List<SubAccount>> = _locations.asStateFlow()

    private val _adAccounts = MutableStateFlow(DemoDataSeeder.demoAdAccounts())
    val adAccounts: StateFlow<List<AdAccount>> = _adAccounts.asStateFlow()

    private val _snapshots = MutableStateFlow(DemoDataSeeder.demoSnapshots())
    val snapshots: StateFlow<List<AttributionSnapshot>> = _snapshots.asStateFlow()

    private val _platforms = MutableStateFlow<List<PlatformInfo>>(emptyList())
    val platforms: StateFlow<List<PlatformInfo>> = _platforms.asStateFlow()

    private val _pipelineWon = MutableStateFlow(184350.0)

    private val _liveCampaigns = MutableStateFlow<List<Campaign>?>(null)

    val allCampaigns: StateFlow<List<Campaign>> = combine(
        repo.campaignsFlow,
        _liveCampaigns
    ) { local, live -> live ?: local }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), emptyList())

    val filteredCampaigns: StateFlow<List<Campaign>> = combine(
        allCampaigns,
        _selectedLocationId
    ) { camps, loc ->
        if (loc.isBlank()) camps else camps.filter { it.locationId == loc }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), emptyList())

    val summary: StateFlow<AnalyticsSummary> = combine(
        filteredCampaigns,
        _pipelineWon
    ) { camps, won ->
        repo.computeAnalyticsSummary(camps, won)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), AnalyticsSummary())

    val allOrders: StateFlow<List<Order>> = repo.ordersFlow.stateIn(
        viewModelScope, SharingStarted.WhileSubscribed(5000), emptyList()
    )

    val orderStats: StateFlow<OrderStats> = combine(allOrders) { arr ->
        repo.computeOrderStats(arr[0])
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), OrderStats())

    val vaultEntries: StateFlow<List<VaultEntity>> = repo.vaultFlow.stateIn(
        viewModelScope, SharingStarted.WhileSubscribed(5000), emptyList()
    )

    val landingPages: StateFlow<List<LandingPageDoc>> = repo.landingPagesFlow.stateIn(
        viewModelScope, SharingStarted.WhileSubscribed(5000), emptyList()
    )

    val catalog: List<ServiceDef> = repo.getCatalog()

    // Toast / feedback banner
    private val _toastMessage = MutableStateFlow<String?>(null)
    val toastMessage: StateFlow<String?> = _toastMessage.asStateFlow()

    // Prefill bridge from AI Studio -> Order Desk
    private val _prefilledOrderService = MutableStateFlow<String?>(null)
    val prefilledOrderService: StateFlow<String?> = _prefilledOrderService.asStateFlow()
    private val _prefilledOrderBrief = MutableStateFlow<String?>(null)
    val prefilledOrderBrief: StateFlow<String?> = _prefilledOrderBrief.asStateFlow()
    private val _prefilledOrderBudget = MutableStateFlow<String?>(null)
    val prefilledOrderBudget: StateFlow<String?> = _prefilledOrderBudget.asStateFlow()

    // AI States
    private val _auditState = MutableStateFlow<AiUiState<DashboardAuditResult>>(AiUiState.Idle)
    val auditState: StateFlow<AiUiState<DashboardAuditResult>> = _auditState.asStateFlow()

    private val _adCopyState = MutableStateFlow<AiUiState<AdCopyPack>>(AiUiState.Idle)
    val adCopyState: StateFlow<AiUiState<AdCopyPack>> = _adCopyState.asStateFlow()

    private val _briefPolishState = MutableStateFlow<AiUiState<String>>(AiUiState.Idle)
    val briefPolishState: StateFlow<AiUiState<String>> = _briefPolishState.asStateFlow()

    private val _decisionState = MutableStateFlow<AiUiState<AdDecisionResult>>(AiUiState.Idle)
    val decisionState: StateFlow<AiUiState<AdDecisionResult>> = _decisionState.asStateFlow()

    private val _docAnalyzeState = MutableStateFlow<AiUiState<String>>(AiUiState.Idle)
    val docAnalyzeState: StateFlow<AiUiState<String>> = _docAnalyzeState.asStateFlow()

    private val _transcribeState = MutableStateFlow<AiUiState<String>>(AiUiState.Idle)
    val transcribeState: StateFlow<AiUiState<String>> = _transcribeState.asStateFlow()

    private val _ocrState = MutableStateFlow<AiUiState<OcrReceiptResult>>(AiUiState.Idle)
    val ocrState: StateFlow<AiUiState<OcrReceiptResult>> = _ocrState.asStateFlow()

    private val _opsCopilotState = MutableStateFlow<AiUiState<OpsCopilotResult>>(AiUiState.Idle)
    val opsCopilotState: StateFlow<AiUiState<OpsCopilotResult>> = _opsCopilotState.asStateFlow()

    private val _brandSuggestState = MutableStateFlow<AiUiState<List<BrandSuggestion>>>(AiUiState.Idle)
    val brandSuggestState: StateFlow<AiUiState<List<BrandSuggestion>>> = _brandSuggestState.asStateFlow()

    private val _chatMessages = MutableStateFlow(
        listOf(
            ChatMessage(
                id = "welcome",
                role = "assistant",
                text = "Welcome to FreakinADs Strategist! Ask about ROAS scaling, Google/Meta/TikTok ad angles, or Bangla QR (Pathao Pay / bKash / Nagad) BDT campaign budgets."
            )
        )
    )
    val chatMessages: StateFlow<List<ChatMessage>> = _chatMessages.asStateFlow()

    private val _chatBusy = MutableStateFlow(false)
    val chatBusy: StateFlow<Boolean> = _chatBusy.asStateFlow()

    private val _chatError = MutableStateFlow<String?>(null)
    val chatError: StateFlow<String?> = _chatError.asStateFlow()

    // Ad groups dialog state
    private val _selectedCampaignGroups = MutableStateFlow<Pair<Campaign, List<AdGroup>>?>(null)
    val selectedCampaignGroups: StateFlow<Pair<Campaign, List<AdGroup>>?> = _selectedCampaignGroups.asStateFlow()

    // Ops unlock state
    private val _opsUnlocked = MutableStateFlow(true)
    val opsUnlocked: StateFlow<Boolean> = _opsUnlocked.asStateFlow()

    init {
        viewModelScope.launch {
            repo.ensureSeeded()
            val settings = repo.connectionSettingsFlow.first()
            _opsUnlocked.value = settings.opsToken.isBlank()
            refreshAgencyData(runProbes = false)
        }
    }

    fun showToast(msg: String) {
        _toastMessage.value = msg
    }

    fun clearToast() {
        _toastMessage.value = null
    }

    fun selectLocation(locId: String) {
        _selectedLocationId.value = locId
        viewModelScope.launch { refreshAgencyData(runProbes = false) }
    }

    fun refreshAgencyData(runProbes: Boolean = false) {
        viewModelScope.launch {
            val settings = connectionSettings.value
            val loc = _selectedLocationId.value
            _locations.value = repo.fetchLocations(settings)
            _adAccounts.value = repo.fetchAdAccounts(settings, loc)
            _snapshots.value = repo.fetchSnapshots(settings, loc)
            _pipelineWon.value = repo.fetchPipelineWon(settings, loc)
            _liveCampaigns.value = repo.syncLiveCampaignsIfConnected(settings, loc)
            _platforms.value = repo.fetchPlatformHealth(settings, loc, runProbes)
        }
    }

    fun buildTimeSeries(campaigns: List<Campaign>, days: Int): List<CampaignTimePoint> =
        repo.buildCampaignTimeSeries(campaigns, days)

    fun buildMediaPlan(budgetUsd: Double, industry: String, objective: String): MediaPlanResult =
        repo.buildMediaPlan(budgetUsd, industry, objective)

    fun generateLandingPage(offer: String, niche: String, location: String, onReady: (LandingPageDoc) -> Unit) {
        viewModelScope.launch {
            val doc = repo.buildLandingPageDoc(offer, niche, location, brand.value)
            repo.saveLandingPage(doc)
            onReady(doc)
            showToast("Offer landing page built & saved!")
        }
    }

    fun createCampaign(
        name: String,
        platform: String,
        objective: String,
        dailyBudget: Double,
        locationId: String,
        headline: String,
        landingUrl: String,
        audience: TargetAudience
    ) {
        viewModelScope.launch {
            runCatching {
                val locName = _locations.value.firstOrNull { it.id == locationId }?.name ?: "Client Account"
                repo.createCampaign(
                    settings = connectionSettings.value,
                    name = name,
                    platform = platform,
                    objective = objective,
                    dailyBudget = dailyBudget,
                    locationId = locationId,
                    locationName = locName,
                    headline = headline,
                    landingUrl = landingUrl,
                    audience = audience
                )
            }.onSuccess {
                refreshAgencyData()
                showToast("Campaign '${it.name}' launched!")
            }.onFailure {
                showToast(it.localizedMessage ?: "Failed to create campaign")
            }
        }
    }

    fun updateCampaign(campaign: Campaign) {
        viewModelScope.launch {
            repo.updateCampaign(connectionSettings.value, campaign)
            showToast("Campaign updated")
        }
    }

    fun toggleCampaign(campaign: Campaign) {
        viewModelScope.launch {
            repo.toggleCampaignStatus(connectionSettings.value, campaign)
            showToast(if (campaign.status == "ACTIVE") "Campaign paused" else "Campaign activated")
        }
    }

    fun deleteCampaign(id: String) {
        viewModelScope.launch {
            repo.deleteCampaign(connectionSettings.value, id)
            showToast("Campaign deleted")
        }
    }

    fun loadAdGroups(campaign: Campaign) {
        viewModelScope.launch {
            val groups = repo.fetchAdGroups(connectionSettings.value, campaign)
            _selectedCampaignGroups.value = campaign to groups
        }
    }

    fun dismissAdGroups() {
        _selectedCampaignGroups.value = null
    }

    fun prefillOrderDesk(serviceKey: String, brief: String, budgetUsd: Double) {
        _prefilledOrderService.value = serviceKey
        _prefilledOrderBrief.value = brief
        _prefilledOrderBudget.value = budgetUsd.toInt().toString()
    }

    fun consumeOrderPrefill() {
        _prefilledOrderService.value = null
        _prefilledOrderBrief.value = null
        _prefilledOrderBudget.value = null
    }

    fun placeOrder(
        clientName: String,
        clientEmail: String,
        clientCompany: String,
        locationId: String?,
        serviceKey: String,
        priority: String,
        budget: Double,
        requirements: String,
        transactionId: String,
        senderPhone: String,
        amountBdt: Double?,
        onCreated: (Order, String) -> Unit
    ) {
        viewModelScope.launch {
            runCatching {
                repo.createOrder(
                    clientName = clientName,
                    clientEmail = clientEmail,
                    clientCompany = clientCompany,
                    locationId = locationId,
                    serviceKey = serviceKey,
                    priority = priority,
                    budget = budget,
                    requirements = requirements,
                    transactionId = transactionId,
                    senderPhone = senderPhone,
                    amountBdt = amountBdt
                )
            }.onSuccess { (order, reply) ->
                onCreated(order, reply)
                showToast("Order ${order.ref} placed!")
            }.onFailure {
                showToast(it.localizedMessage ?: "Failed to place order")
            }
        }
    }

    fun advanceOrder(order: Order, targetStatus: String, message: String, campaignId: String? = null, deliveryNote: String? = null) {
        viewModelScope.launch {
            runCatching {
                repo.advanceOrder(order, targetStatus, message, campaignId, deliveryNote)
            }.onSuccess {
                showToast("Order ${it.ref} moved to $targetStatus")
            }.onFailure {
                showToast(it.localizedMessage ?: "Cannot advance order")
            }
        }
    }

    fun cancelOrder(order: Order, reason: String) {
        viewModelScope.launch {
            runCatching { repo.cancelOrder(order, reason) }
                .onSuccess { showToast("Order ${it.ref} cancelled") }
                .onFailure { showToast(it.localizedMessage ?: "Cancel failed") }
        }
    }

    fun addOrderComment(order: Order, message: String) {
        viewModelScope.launch {
            runCatching { repo.addClientComment(order, message) }
                .onSuccess { showToast("Update sent to agency team") }
                .onFailure { showToast(it.localizedMessage ?: "Failed to post update") }
        }
    }

    fun confirmOrderDelivery(order: Order, rating: Int, feedback: String) {
        viewModelScope.launch {
            runCatching { repo.confirmDelivery(order, rating, feedback) }
                .onSuccess { showToast("Delivery confirmed ⭐ Thank you!") }
                .onFailure { showToast(it.localizedMessage ?: "Confirmation failed") }
        }
    }

    fun submitOrderPayment(order: Order, trxId: String, senderPhone: String, amountBdt: Double?) {
        viewModelScope.launch {
            runCatching { repo.submitOrderPayment(order, trxId, senderPhone, amountBdt) }
                .onSuccess { showToast("Bangla QR payment submitted for verification") }
                .onFailure { showToast(it.localizedMessage ?: "Payment submission failed") }
        }
    }

    fun verifyOrderPayment(order: Order) {
        viewModelScope.launch {
            runCatching { repo.verifyOrderPayment(order) }
                .onSuccess { showToast("Payment marked PAID ✅") }
                .onFailure { showToast(it.localizedMessage ?: "Verification failed") }
        }
    }

    fun unlockOps(enteredToken: String) {
        val required = connectionSettings.value.opsToken
        if (required.isBlank() || enteredToken.trim().equals(required.trim(), ignoreCase = true)) {
            _opsUnlocked.value = true
            showToast("Ops Console unlocked")
        } else {
            showToast("Invalid Ops Token")
        }
    }

    fun saveBrand(updated: BrandConfig) {
        viewModelScope.launch {
            repo.saveBrand(updated)
            showToast("White-label brand saved")
        }
    }

    fun resetBrand() {
        viewModelScope.launch {
            repo.resetBrand()
            showToast("Brand restored to FreakinADs defaults")
        }
    }

    fun saveConnectionSettings(settings: ConnectionSettings) {
        viewModelScope.launch {
            repo.saveConnectionSettings(settings)
            _opsUnlocked.value = settings.opsToken.isBlank()
            refreshAgencyData(runProbes = true)
            showToast("Connection settings updated")
        }
    }

    fun saveToVault(category: String, title: String, content: String) {
        viewModelScope.launch {
            val key = "vault-${System.currentTimeMillis()}"
            repo.saveVaultEntry(key, category, title, content)
            showToast("Saved '$title' to Client Vault")
        }
    }

    fun deleteVaultEntry(key: String) {
        viewModelScope.launch {
            repo.deleteVaultEntry(key)
            showToast("Vault item removed")
        }
    }

    // ---------------- AI Logic Operations ----------------

    fun runDashboardAudit() {
        viewModelScope.launch {
            _auditState.value = AiUiState.Loading
            try {
                val res = aiRepo.generateDashboardAudit(filteredCampaigns.value)
                _auditState.value = AiUiState.Success(res)
            } catch (e: TimeoutCancellationException) {
                Log.e(TAG, "Dashboard audit timed out", e)
                _auditState.value = AiUiState.Error("Audit timed out. Please retry.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Dashboard audit failed", e)
                _auditState.value = AiUiState.Error(e.localizedMessage ?: "AI audit failed.")
            }
        }
    }

    fun generateAdCopy(offer: String, niche: String, geo: String, tone: String, platform: String) {
        viewModelScope.launch {
            _adCopyState.value = AiUiState.Loading
            try {
                val pack = aiRepo.generateAdCopyPack(offer, niche, geo, tone, platform)
                _adCopyState.value = AiUiState.Success(pack)
            } catch (e: TimeoutCancellationException) {
                Log.e(TAG, "Ad copy timed out", e)
                _adCopyState.value = AiUiState.Error("Ad copy generation timed out. Please try again.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Ad copy failed", e)
                _adCopyState.value = AiUiState.Error(e.localizedMessage ?: "Ad copy generation failed.")
            }
        }
    }

    fun polishOrderBrief(rawBrief: String, onComplete: (String) -> Unit) {
        if (rawBrief.isBlank()) {
            showToast("Enter a rough brief first")
            return
        }
        viewModelScope.launch {
            _briefPolishState.value = AiUiState.Loading
            try {
                val result = aiRepo.polishBrief(rawBrief) { partial ->
                    _briefPolishState.value = AiUiState.Streaming(partial)
                }
                _briefPolishState.value = AiUiState.Success(result)
                onComplete(result)
            } catch (e: TimeoutCancellationException) {
                _briefPolishState.value = AiUiState.Error("Brief polish timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Brief polish failed", e)
                _briefPolishState.value = AiUiState.Error(e.localizedMessage ?: "Brief polish failed.")
            }
        }
    }

    fun sendStrategistMessage(userText: String) {
        val clean = userText.trim()
        if (clean.isBlank() || _chatBusy.value) return
        val historySnapshot = _chatMessages.value.filter { !it.isStreaming }
        val userMsg = ChatMessage("u-${System.currentTimeMillis()}", "user", clean)
        val assistantId = "a-${System.currentTimeMillis()}"
        _chatMessages.value = historySnapshot + userMsg + ChatMessage(assistantId, "assistant", "", isStreaming = true)
        _chatBusy.value = true
        _chatError.value = null

        viewModelScope.launch {
            try {
                val sum = summary.value
                val portfolioContext = "${sum.totalCampaigns} campaigns (${sum.activeCampaigns} active), $${sum.spend} spend, ${sum.leads} leads, $${sum.pipelineValue} pipeline (${sum.roi}x ROAS)."
                val finalReply = aiRepo.streamStrategistChat(
                    historyMessages = historySnapshot,
                    userMessage = clean,
                    brand = brand.value,
                    portfolioSummary = portfolioContext
                ) { partial ->
                    _chatMessages.value = _chatMessages.value.map {
                        if (it.id == assistantId) it.copy(text = partial, isStreaming = true) else it
                    }
                }
                _chatMessages.value = _chatMessages.value.map {
                    if (it.id == assistantId) it.copy(text = finalReply.ifBlank { "No response received." }, isStreaming = false) else it
                }
            } catch (e: TimeoutCancellationException) {
                _chatError.value = "Strategist response timed out. Please retry."
                _chatMessages.value = _chatMessages.value.filterNot { it.id == assistantId }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Strategist chat failed", e)
                _chatError.value = e.localizedMessage ?: "Strategist chat failed."
                _chatMessages.value = _chatMessages.value.filterNot { it.id == assistantId }
            } finally {
                _chatBusy.value = false
            }
        }
    }

    fun scoreAdDraft(
        campaignName: String,
        platform: String,
        objective: String,
        dailyBudget: Double,
        headline: String,
        adCopy: String,
        offer: String,
        targetAudience: String,
        bitmap: Bitmap?
    ) {
        viewModelScope.launch {
            _decisionState.value = AiUiState.Loading
            try {
                val res = aiRepo.scoreAndDecideAd(
                    campaignName, platform, objective, dailyBudget,
                    headline, adCopy, offer, targetAudience, bitmap
                )
                _decisionState.value = AiUiState.Success(res)
            } catch (e: TimeoutCancellationException) {
                _decisionState.value = AiUiState.Error("Ad evaluation timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Ad scorer failed", e)
                _decisionState.value = AiUiState.Error(e.localizedMessage ?: "Ad evaluation failed.")
            }
        }
    }

    fun analyzeDocument(bytes: ByteArray?, mimeType: String, fileName: String, mode: String, question: String, pastedText: String) {
        viewModelScope.launch {
            _docAnalyzeState.value = AiUiState.Loading
            try {
                val full = aiRepo.analyzeDocument(bytes, mimeType, fileName, mode, question, pastedText) { partial ->
                    _docAnalyzeState.value = AiUiState.Streaming(partial)
                }
                _docAnalyzeState.value = AiUiState.Success(full)
            } catch (e: TimeoutCancellationException) {
                _docAnalyzeState.value = AiUiState.Error("Document analysis timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Doc analysis failed", e)
                _docAnalyzeState.value = AiUiState.Error(e.localizedMessage ?: "Document analysis failed.")
            }
        }
    }

    fun transcribeAudio(bytes: ByteArray, mimeType: String) {
        viewModelScope.launch {
            _transcribeState.value = AiUiState.Loading
            try {
                val text = aiRepo.transcribeAudio(bytes, mimeType) { partial ->
                    _transcribeState.value = AiUiState.Streaming(partial)
                }
                _transcribeState.value = AiUiState.Success(text)
            } catch (e: TimeoutCancellationException) {
                _transcribeState.value = AiUiState.Error("Transcription timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Audio transcription failed", e)
                _transcribeState.value = AiUiState.Error(e.localizedMessage ?: "Audio transcription failed.")
            }
        }
    }

    fun scanBanglaReceipt(bitmap: Bitmap?, rawText: String, expectedBdt: Double) {
        viewModelScope.launch {
            _ocrState.value = AiUiState.Loading
            try {
                val res = aiRepo.scanBanglaQrReceipt(bitmap, rawText, expectedBdt)
                _ocrState.value = AiUiState.Success(res)
            } catch (e: TimeoutCancellationException) {
                _ocrState.value = AiUiState.Error("Receipt OCR timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Receipt OCR failed", e)
                _ocrState.value = AiUiState.Error(e.localizedMessage ?: "Receipt OCR failed.")
            }
        }
    }

    fun resetOcrState() {
        _ocrState.value = AiUiState.Idle
    }

    fun runOpsCopilot(order: Order) {
        viewModelScope.launch {
            _opsCopilotState.value = AiUiState.Loading
            try {
                val svc = catalog.firstOrNull { it.key == order.serviceType }
                val res = aiRepo.generateOpsCopilot(order, svc, brand.value)
                _opsCopilotState.value = AiUiState.Success(res)
            } catch (e: TimeoutCancellationException) {
                _opsCopilotState.value = AiUiState.Error("Ops Co-Pilot timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Ops copilot failed", e)
                _opsCopilotState.value = AiUiState.Error(e.localizedMessage ?: "Ops Co-Pilot failed.")
            }
        }
    }

    fun generateBrandIdeas(seed: String) {
        viewModelScope.launch {
            _brandSuggestState.value = AiUiState.Loading
            try {
                val res = aiRepo.generateBrandSuggestions(seed)
                _brandSuggestState.value = AiUiState.Success(res)
            } catch (e: TimeoutCancellationException) {
                _brandSuggestState.value = AiUiState.Error("Brand idea generation timed out.")
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Log.e(TAG, "Brand gen failed", e)
                _brandSuggestState.value = AiUiState.Error(e.localizedMessage ?: "Brand suggestion failed.")
            }
        }
    }
}
