package crudgen

import "testing"

func TestNewSpecParsesFields(t *testing.T) {
	spec, err := NewSpec("Product", []string{"name:string", "price:float", "active:bool"})
	if err != nil {
		t.Fatalf("NewSpec returned error: %v", err)
	}
	if spec.Name != "Product" {
		t.Fatalf("expected Product, got %s", spec.Name)
	}
	if spec.Package != "products" {
		t.Fatalf("expected products package, got %s", spec.Package)
	}
	if spec.Fields[1].GoName != "Price" || spec.Fields[1].GoType != "float64" {
		t.Fatalf("unexpected price field: %+v", spec.Fields[1])
	}
}

func TestNewSpecRejectsUnknownType(t *testing.T) {
	_, err := NewSpec("Product", []string{"metadata:json"})
	if err == nil {
		t.Fatal("expected unsupported type error")
	}
}
