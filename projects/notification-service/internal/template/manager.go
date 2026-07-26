package template

import (
	"fmt"
	"log/slog"
	"strings"
)

// Template represents a notification template.
type Template struct {
	Name      string
	Subject   string
	Body      string
	EventType string
}

// Manager manages notification templates.
type Manager struct {
	templates map[string]*Template
}

// NewManager creates a new template manager and registers all default templates.
func NewManager() *Manager {
	m := &Manager{
		templates: make(map[string]*Template),
	}
	m.registerDefaultTemplates()
	return m
}

// GetTemplate returns a template by event type.
func (m *Manager) GetTemplate(eventType string) *Template {
	tmpl, ok := m.templates[eventType]
	if !ok {
		slog.Warn("Template not found", "event_type", eventType)
		return nil
	}
	return tmpl
}

// Render renders a template with the given data.
func (m *Manager) Render(tmpl *Template, data map[string]string) (string, string) {
	subject := m.renderString(tmpl.Subject, data)
	body := m.renderString(tmpl.Body, data)
	return subject, body
}

// GetAllTemplates returns all registered templates.
func (m *Manager) GetAllTemplates() []*Template {
	result := make([]*Template, 0, len(m.templates))
	for _, t := range m.templates {
		result = append(result, t)
	}
	return result
}

// GetTemplateNames returns all template names.
func (m *Manager) GetTemplateNames() []string {
	names := make([]string, 0, len(m.templates))
	for name := range m.templates {
		names = append(names, name)
	}
	return names
}

// RegisterTemplate registers a new template.
func (m *Manager) RegisterTemplate(tmpl *Template) {
	m.templates[tmpl.EventType] = tmpl
	slog.Info("Template registered", "event_type", tmpl.EventType, "name", tmpl.Name)
}

// renderString renders a template string with data substitution.
func (m *Manager) renderString(s string, data map[string]string) string {
	result := s
	for key, value := range data {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

// registerDefaultTemplates registers all default notification templates.
func (m *Manager) registerDefaultTemplates() {
	m.templates["order.created"] = &Template{
		Name:      "Order Created",
		Subject:   "Ваш заказ #{{order_id}} создан",
		Body:      strings.Join([]string{
			"Здравствуйте!",
			"Ваш заказ #{{order_id}} успешно создан.",
			"Сумма: {{total_amount}} {{currency}}",
			"Количество товаров: {{item_count}}",
			"Мы уведомим вас, когда заказ будет отправлен.",
			"",
			"С уважением,",
			"Команда Marketplace",
		}, "\n"),
		EventType: "order.created",
	}

	m.templates["order.status_changed"] = &Template{
		Name:      "Order Status Changed",
		Subject:   "Ваш заказ #{{order_id}} - {{to_status}}",
		Body: strings.Join([]string{
			"Здравствуйте!",
			"Статус вашего заказа #{{order_id}} изменен.",
			"Статус был: {{from_status}}",
			"Новый статус: {{to_status}}",
			"",
			"С уважением,",
			"Команда Marketplace",
		}, "\n"),
		EventType: "order.status_changed",
	}

	m.templates["payment.completed"] = &Template{
		Name:      "Payment Completed",
		Subject:   "Платеж #{{payment_id}} успешно оплачен",
		Body: strings.Join([]string{
			"Здравствуйте!",
			"Платеж #{{payment_id}} на сумму {{amount}} успешно обработан.",
			"Средства списаны с вашего счета.",
			"",
			"С уважением,",
			"Команда Marketplace",
		}, "\n"),
		EventType: "payment.completed",
	}

	m.templates["payment.failed"] = &Template{
		Name:      "Payment Failed",
		Subject:   "Платеж #{{payment_id}} не прошел",
		Body: strings.Join([]string{
			"Здравствуйте!",
			"Платеж #{{payment_id}} на сумму {{amount}} не прошел.",
			"Причина: {{reason}}",
			"Пожалуйста, проверьте данные вашей карты или попробуйте другой способ оплаты.",
			"",
			"С уважением,",
			"Команда Marketplace",
		}, "\n"),
		EventType: "payment.failed",
	}

	slog.Info("Default templates registered", "count", len(m.templates))
}
