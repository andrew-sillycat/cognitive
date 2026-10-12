package main

import (
	"context"
	"fmt"

	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/harvestschedule"
)

type dataSupplyScheduleInfoProvider struct {
	store foundrydatasupply.DataSupplyStore
}

func (p dataSupplyScheduleInfoProvider) Info(ctx context.Context, srcID string) (harvestschedule.DataSourceInfo, error) {
	if p.store == nil {
		return harvestschedule.DataSourceInfo{}, fmt.Errorf("data source registry is unavailable")
	}
	record, err := p.store.GetByID(ctx, srcID)
	if err != nil {
		return harvestschedule.DataSourceInfo{}, err
	}
	if record == nil {
		return harvestschedule.DataSourceInfo{}, fmt.Errorf("data source %q not found", srcID)
	}
	return harvestschedule.DataSourceInfo{
		Name: record.Name, Type: record.Type, Category: record.Category,
		Host: dataSourceLocation(record.Connection), DB: dataSourceDatabase(record.Connection), Status: record.Status,
	}, nil
}

func (p dataSupplyScheduleInfoProvider) Objects(ctx context.Context, srcID string) ([]string, error) {
	if p.store == nil {
		return nil, fmt.Errorf("data source registry is unavailable")
	}
	record, err := p.store.GetByID(ctx, srcID)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, fmt.Errorf("data source %q not found", srcID)
	}
	items := make([]string, 0, len(record.Objects))
	for _, object := range record.Objects {
		if object.Name != "" {
			items = append(items, object.Name)
		}
	}
	return items, nil
}

func dataSourceLocation(connection map[string]any) string {
	if connection == nil {
		return ""
	}
	if host, ok := connection["host"]; ok {
		value := fmt.Sprint(host)
		if port, ok := connection["port"]; ok {
			value += ":" + fmt.Sprint(port)
		}
		return value
	}
	for _, key := range []string{"base_url", "broker", "path"} {
		if value, ok := connection[key]; ok {
			return fmt.Sprint(value)
		}
	}
	return ""
}

func dataSourceDatabase(connection map[string]any) string {
	if connection == nil {
		return ""
	}
	if value, ok := connection["database"]; ok {
		return fmt.Sprint(value)
	}
	return ""
}
