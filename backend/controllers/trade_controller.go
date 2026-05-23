package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"pensionapp/backend/database"
	"pensionapp/backend/models"
	"pensionapp/backend/services"
	"pensionapp/backend/shared/events"
)

// CreateTradeInstruction creates a new trade instruction
func CreateTradeInstruction(ctx *gin.Context) {
	var payload models.PensionTradeInstruction
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set defaults
	payload.ID = uuid.New()
	payload.Status = "DRAFT"
	payload.CreatedAt = time.Now()
	payload.UpdatedAt = time.Now()

	// Assign ID to lines
	for i := range payload.Lines {
		payload.Lines[i].ID = uuid.New()
		payload.Lines[i].InstructionID = payload.ID
	}

	if err := database.GetDB().Create(&payload).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create trade instruction: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, payload)
}

// AuthorizeTradeInstruction authorizes a trade instruction with PENCOM compliance checks
func AuthorizeTradeInstruction(ctx *gin.Context) {
	id := ctx.Param("id")
	userID, _ := uuid.Parse(ctx.GetString("user_id"))

	// Verify existence with Preloads for validation
	var instruction models.PensionTradeInstruction
	if err := database.GetDB().Preload("Lines.Instrument.AssetClass").First(&instruction, "id = ?", id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Instruction not found"})
		return
	}

	if instruction.Status != "DRAFT" && instruction.Status != "PENDING_AUTH" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Instruction not in correct state"})
		return
	}

	// === PENCOM REGULATION COMPLIANCE CHECKS ===
	// 1. State/FG Bond Investment Eligibility (PENCOM/CIR/PSP/12/02)
	bondSvc := services.NewGovernmentBondService()
	for _, line := range instruction.Lines {
		assetClass := line.Instrument.AssetClass.Name
		// Check for Government/State Bonds
		if isGovernmentBond(assetClass) {
			issuerName := line.Instrument.Issuer
			allowed, reason, err := bondSvc.CheckBondInvestmentAllowedByName(issuerName)
			if err != nil {
				// Failed to check - block for safety
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify bond eligibility: " + err.Error()})
				return
			}
			if !allowed {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"error":      "Trade blocked for regulatory compliance",
					"detail":     "Issuer '" + issuerName + "' is not eligible for pension fund investment.",
					"reason":     reason,
					"regulation": "PENCOM/CIR/PSP/12/02",
				})
				return
			}
		}
	}

	// BYPASS TEMPORAL FOR DEMO/TESTING IF SERVER NOT RUNNING
	// Direct Status Update - Use Table() to avoid GORM updating associations
	if err := database.GetDB().Table("pension_trade_instructions").
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        "AUTHORIZED",
			"authorized_by": userID,
		}).Error; err != nil {
		fmt.Printf("Error updating instruction status: %v\n", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update instruction status: " + err.Error()})
		return
	}

	// Publish TradeExecuted event
	events.GetBus().Publish(events.NewEvent(
		events.TradeExecuted,
		instruction.TenantID.String(),
		map[string]any{
			"instruction_id": instruction.ID,
			"workflow_id":    "bypass-temporal-" + uuid.New().String(),
			"user_id":        userID.String(),
			"status":         "PROCESSING",
		},
	))

	ctx.JSON(http.StatusOK, gin.H{
		"message":     "Trade authorized (Temporal Bypassed)",
		"workflow_id": "bypass",
		"run_id":      "bypass",
	})
}

// SettleTradeInstruction settles a trade instruction
func SettleTradeInstruction(ctx *gin.Context) {
	instructionID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid instruction ID"})
		return
	}

	opService := services.NewPensionOperationService()
	if err := opService.SettleTrade(instructionID); err != nil {
		fmt.Printf("Error settling trade %s: %v\n", instructionID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Trade settled successfully"})
}

// GetTradeInstructions fetches trade instructions for the current tenant
func GetTradeInstructions(ctx *gin.Context) {
	// Tenant context
	tenantID := uuid.Nil
	if tid, exists := ctx.Get("tenant_id"); exists {
		if idStr, ok := tid.(string); ok {
			if parsedID, err := uuid.Parse(idStr); err == nil {
				tenantID = parsedID
			}
		}
	}

	var instructions []models.PensionTradeInstruction
	query := database.GetDB().
		Preload("Lines.Instrument").
		Preload("Lines.Instrument.AssetClass"). // Needed for UI type display
		Order("created_at desc").
		Limit(50)

	if tenantID != uuid.Nil {
		query = query.Where("tenant_id = ?", tenantID)
	}

	if err := query.Find(&instructions).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch instructions"})
		return
	}

	ctx.JSON(http.StatusOK, instructions)
}

func isGovernmentBond(assetClass string) bool {
	// Simple heuristic based on known asset class names
	ac := strings.ToLower(assetClass)
	return strings.Contains(ac, "bond") && (strings.Contains(ac, "state") || strings.Contains(ac, "gov") || strings.Contains(ac, "fg") || strings.Contains(ac, "federal"))
}
